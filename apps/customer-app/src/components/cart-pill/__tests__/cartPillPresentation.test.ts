import { describe, expect, test } from 'bun:test';
import type { CartPillSnapshot } from '../cartPillMachine';
import {
  buildCartPillSnapshot,
  cartPillBottomOffset,
  cartPillCopy,
  freeDeliveryStripBottomOffset,
  isCartRoute,
  isOnboardingRoute,
  isPillHiddenRoute,
  isPillShoppingRoute,
  shouldShowFreeDeliveryNudge,
  shouldFinishHiddenExit,
} from '../cartPillPresentation';
import { destinationTabRoute } from '../../feed/bottomBarModel';
import type { CartSnapshotRow } from '../../../lib/cartSnapshot';
import type { ImOfferData } from '../../../api/offer';
import {
  CART_PILL_LAYOUT,
  CART_PILL_MOTION,
  CART_PILL_PROGRESS,
  cartPillDimensions,
  cartPillVisibilityIntent,
  motionDuration,
  shouldBounceForIncrement,
} from '../cartPillMotion';
import { COMPACT_CART_CONTENT, compactCartTextBlockHeight } from '../compactCartLayout';

const snapshot = (itemCount: number): CartPillSnapshot => ({
  itemCount,
  lines: [],
  stackItems: [],
});

const line = (productId: string, qty: number): CartSnapshotRow => ({
  lineId: `${productId}:${productId}-v`,
  productId,
  variantId: `${productId}-v`,
  name: productId,
  image: `${productId}.webp`,
  label: '1 pack',
  qty,
});

describe('cart pill presentation snapshot', () => {
  test('expands each quantity into an authoritative per-unit stack', () => {
    const result = buildCartPillSnapshot([line('a', 2), line('b', 1)], 3, undefined);

    expect(result.stackItems.map((item) => item.productId)).toEqual([
      'a',
      'a',
      'b',
    ]);
    expect(result.stackItems.map((item) => item.key)).toEqual([
      'a:a-v:0',
      'a:a-v:1',
      'b:b-v:0',
    ]);
  });

});

describe('approved Zapna basket asset', () => {
  test('keeps three animation layers and the lightning cutout', async () => {
    const svg = await Bun.file(
      new URL(
        '../../../../assets/illustrations/zapna-basket.svg',
        import.meta.url
      )
    ).text();

    expect(svg).toContain('id="basket-back"');
    expect(svg).toContain('id="product-slot"');
    expect(svg).toContain('id="basket-front"');
    expect(svg).toContain('fill-rule="evenodd"');
  });

  test('renderer layers the product between the back and front vectors', async () => {
    const file = Bun.file(new URL('../ZapnaBasket.tsx', import.meta.url));
    expect(await file.exists()).toBe(true);
    const source = await file.text();
    const back = source.indexOf('xml={BASKET_BACK_XML}');
    const product = source.indexOf('<ProductArtwork');
    const front = source.indexOf('xml={BASKET_FRONT_XML}');

    expect(back).toBeGreaterThan(-1);
    expect(product).toBeGreaterThan(back);
    expect(front).toBeGreaterThan(product);
    expect(source).toContain('SvgXml');
  });
});

describe('multi-segment offer progress', () => {
  test('renders role-driven segments; colors resolve client-side (no wire hex)', async () => {
    const source = await Bun.file(
      new URL('../MultiSegmentProgress.tsx', import.meta.url)
    ).text();
    const layout = await Bun.file(
      new URL('../offerSegments.ts', import.meta.url)
    ).text();

    expect(source).toContain('CART_PILL_PROGRESS.trackHeight');
    expect(source).toContain('CART_PILL_MOTION.progressMs');
    expect(source).toContain('reducedMotion');
    expect(source).toContain('accessibilityElementsHidden');
    expect(source).not.toContain('accessibilityRole="progressbar"');
    // The wire carries semantic roles; the only place a color is chosen is the client map.
    expect(layout).toContain('ROLE_COLOR');
    expect(layout).not.toMatch(/ZapSaver|Max Saver|membership/);
  });
});

describe('shell and celebration choreography', () => {
  test('runs first add as basket, product receive, then shell content', async () => {
    const entrance = await Bun.file(
      new URL('../CartBasketEntrance.tsx', import.meta.url)
    ).text();
    const view = await Bun.file(
      new URL('../CartPillView.tsx', import.meta.url)
    ).text();

    expect(CART_PILL_MOTION).toMatchObject({
      basketAppearMs: 400,
      basketItemMs: 200,
      basketReceiveDelayMs: 100,
      basketReceiveMs: 400,
      firstAddShellDelayMs: 900,
      firstAddContentDelayMs: 1200,
      firstAddEntryMs: 1600,
    });
    expect(entrance).toContain('withSequence');
    expect(entrance).toContain('const productHoldMs =');
    expect(entrance).toContain('withDelay(productHoldMs');
    expect(entrance).toContain(
      'const productVisibility = useSharedValue(0)'
    );
    expect(entrance).toContain('opacity: productVisibility.value');
    expect(entrance).not.toContain('opacity: product.value');
    expect(entrance).toContain('CART_PILL_MOTION.firstAddEntryMs');
    expect(view).toContain('CART_PILL_MOTION.firstAddShellDelayMs');
    expect(view).toContain('CART_PILL_MOTION.firstAddContentDelayMs');
    expect(view).toContain('easing: Easing.out(Easing.back(1.2))');
  });

  test('keeps the first-add basket in the shell lane and withholds the settled stack', async () => {
    const view = await Bun.file(
      new URL('../CartPillView.tsx', import.meta.url)
    ).text();
    const expanded = await Bun.file(
      new URL('../ExpandedCartPill.tsx', import.meta.url)
    ).text();

    expect(view).toContain('bottom: 0');
    expect(view).not.toContain('bottom: fullHeight - 8');
    expect(view).toContain("showStack={state.mode !== 'firstEntering'}");
    expect(expanded).toContain('showStack &&');
  });

  test('resolves the incoming product and uses the recovered framed card', async () => {
    const entrance = await Bun.file(
      new URL('../CartBasketEntrance.tsx', import.meta.url)
    ).text();
    const basket = await Bun.file(
      new URL('../ZapnaBasket.tsx', import.meta.url)
    ).text();

    // No product photography ships (F-007): the incoming product is named, never fetched,
    // and the basket slot renders the one shared artwork component.
    expect(entrance).toContain('productName={productName}');
    expect(entrance).not.toContain('resolveImage');
    expect(entrance).not.toContain('productImage');
    expect(basket).toContain('<ProductArtwork name={productName}');
    expect(basket).not.toContain('expo-image');
    expect(basket).toContain('width: 38');
    expect(basket).toContain('height: 38');
    expect(basket).toContain('borderWidth: 1');
    expect(basket).toContain('borderColor: tokens.color.primary');
    expect(basket).toContain('backgroundColor: tokens.color.surface');
  });

  test('bounces only for an unseen increment mutation', () => {
    expect(shouldBounceForIncrement(undefined, undefined)).toBe(false);
    expect(
      shouldBounceForIncrement(
        { id: 2, type: 'decrement', productId: 'a', variantId: 'v' },
        1
      )
    ).toBe(false);
    expect(
      shouldBounceForIncrement(
        {
          id: 2,
          type: 'increment',
          productId: 'a',
          variantId: 'v',
          image: 'a.webp',
        },
        2
      )
    ).toBe(false);
    expect(
      shouldBounceForIncrement(
        {
          id: 3,
          type: 'increment',
          productId: 'a',
          variantId: 'v',
          image: 'a.webp',
        },
        2
      )
    ).toBe(true);
    expect(
      shouldBounceForIncrement(
        {
          id: 4,
          type: 'increment',
          productId: 'a',
          variantId: 'v',
          image: 'a.webp',
        },
        3,
        true
      )
    ).toBe(false);
  });

  test('uses generation-safe Zapna-only overlays and a separate width haptic', async () => {
    const sparkle = await Bun.file(
      new URL('../SparkleBurst.tsx', import.meta.url)
    ).text();
    const view = await Bun.file(
      new URL('../CartPillView.tsx', import.meta.url)
    ).text();

    expect(sparkle).toContain('generation');
    expect(sparkle).toContain('runOnJS');
    expect(sparkle).toContain('CART_PILL_MOTION.postNudgeDelayMs');
    expect(sparkle).not.toMatch(/ZapSaver|Max Saver|membership/);
    expect(view).toContain('CartBasketEntrance');
    expect(view).toContain('SparkleBurst');
    expect(view).toContain('shellDip');
    expect(view).toContain('hapticCartPillWidthTransition');
  });

  test('uses the recovered shell reveal, basket offset, and Zapna amber', async () => {
    const entrance = await Bun.file(
      new URL('../CartBasketEntrance.tsx', import.meta.url)
    ).text();
    const view = await Bun.file(
      new URL('../CartPillView.tsx', import.meta.url)
    ).text();

    expect(entrance).toContain('BASKET_ENTRY_OFFSET_Y = 65');
    expect(view).toContain('shellReveal');
    expect(view).toContain('CART_PILL_MOTION.shellAppearMs');
    expect(view).toContain('backgroundColor: tokens.color.primary');
  });
});

describe('cart pill copy', () => {
  const progressingOffer = {
    movCrossed: false,
    progressingNudges: [{ title: { text: 'Add ₹59 more to unlock FREE DELIVERY' } }],
    postNudges: [],
  } as unknown as ImOfferData;
  const crossedOffer = {
    movCrossed: true,
    progressingNudges: [],
    postNudges: [{ title: { text: 'FREE DELIVERY UNLOCKED' } }],
  } as unknown as ImOfferData;

  test('expanded copy shows the progressing nudge before crossing', () => {
    const copy = cartPillCopy('expanded', snapshot(2), progressingOffer);
    expect(copy.headline).toBe('Add ₹59 more to unlock FREE DELIVERY');
    expect(copy.itemLabel).toBe('2 ITEMS');
  });

  test('expanded copy shows the post nudge after crossing; compact stays CART', () => {
    expect(cartPillCopy('expanded', snapshot(2), crossedOffer).headline).toBe(
      'FREE DELIVERY UNLOCKED'
    );
    expect(cartPillCopy('compact', snapshot(2), crossedOffer).headline).toBe('CART');
  });

  test('expanded copy falls back to CART when no offer resolved', () => {
    expect(cartPillCopy('expanded', snapshot(2), null).headline).toBe('CART');
  });

  test('the offer reaches assistive tech in both states (F-065)', () => {
    // `MultiSegmentProgress` hides itself from the tree, and the compact label used to be a
    // bare "Open cart, N ITEMS" — so the offer was announced in neither state.
    expect(cartPillCopy('expanded', snapshot(2), progressingOffer).accessibilityLabel).toBe(
      'Add ₹59 more to unlock FREE DELIVERY. Open cart, 2 ITEMS'
    );
    expect(cartPillCopy('compact', snapshot(2), progressingOffer).accessibilityLabel).toBe(
      'Add ₹59 more to unlock FREE DELIVERY. Open cart, 2 ITEMS'
    );
    expect(cartPillCopy('compact', snapshot(2), null).accessibilityLabel).toBe(
      'Open cart, 2 ITEMS'
    );
  });

  test('an unreconciled desired list is announced, not silently disagreed with (F-073)', () => {
    expect(cartPillCopy('compact', snapshot(2), null, true).accessibilityLabel).toBe(
      'Open cart, 2 ITEMS, not up to date'
    );
    expect(cartPillCopy('compact', snapshot(2), null, false).accessibilityLabel).toBe(
      'Open cart, 2 ITEMS'
    );
  });

  test('all copy excludes ZapSaver, membership, progress, and savings claims', () => {
    const strings = [
      ...Object.values(cartPillCopy('expanded', snapshot(1), progressingOffer)),
      ...Object.values(cartPillCopy('expanded', snapshot(2), crossedOffer)),
      ...Object.values(cartPillCopy('compact', snapshot(3), crossedOffer)),
    ].join(' ');
    expect(strings).not.toContain('ZapSaver');
    expect(strings).not.toContain('Zapna One');
    expect(strings).not.toContain('progress');
    expect(strings).not.toContain('SAVED');
  });
});

describe('reverse-engineered geometry', () => {
  test('matches the 384dp runtime capture with the progress-bearing shell', () => {
    expect(cartPillDimensions(384, 1)).toEqual({
      fullWidth: 328,
      compactWidth: 160,
      fullHeight: 53,
      compactHeight: 53,
      compactRadius: 12,
    });
  });

  test('expanded width uses 28dp side margins and caps at 374dp', () => {
    expect(cartPillDimensions(320, 1).fullWidth).toBe(264);
    expect(cartPillDimensions(384, 1).fullWidth).toBe(328);
    expect(cartPillDimensions(500, 1).fullWidth).toBe(374);
  });

  test('compact width is a fixed 160dp instead of a viewport percentage', () => {
    expect(cartPillDimensions(320, 1).compactWidth).toBe(160);
    expect(cartPillDimensions(384, 1).compactWidth).toBe(160);
    expect(cartPillDimensions(480, 1).compactWidth).toBe(160);
  });

  test('accessibility expands from the same text scale without exceeding full width', () => {
    const normal = cartPillDimensions(384, 1);
    const large = cartPillDimensions(384, 2);
    expect(large.compactWidth).toBeGreaterThan(normal.compactWidth);
    expect(large.compactWidth).toBeLessThanOrEqual(large.fullWidth);
    expect(large.compactHeight).toBeGreaterThan(normal.compactHeight);
    expect(large.fullHeight).toBeGreaterThan(normal.fullHeight);
    expect(large.compactRadius).toBeGreaterThan(normal.compactRadius);
  });

  test('locks the recovered shell and six-second behavior', () => {
    expect(CART_PILL_LAYOUT).toEqual({
      expandedSideMargin: 28,
      expandedMaxWidth: 374,
      shellHeight: 53,
      compactWidth: 160,
      shellRadius: 12,
      compactAccessibilityWidthStep: 48,
      accessibilityHeightStep: 24,
      accessibilityRadiusStep: 12,
      compactLift: 10,
      tabBarHeight: 56,
      plpGap: 12,
    });
    expect(CART_PILL_PROGRESS).toEqual({
      slotHeight: 15,
      trackHeight: 3,
      radius: 8,
      horizontalInset: 12,
      bottomInset: 2,
    });
    expect(CART_PILL_MOTION).toMatchObject({
      firstAddHoldMs: 6000,
      postNudgeDelayMs: 350,
      postNudgeHoldMs: 3000,
      progressMs: 300,
      pressMs: 150,
      basketAppearMs: 400,
      basketItemMs: 200,
      shellAppearMs: 500,
      stackRepositionMs: 200,
      incomingScaleMs: 400,
      incomingDropDelayMs: 100,
      incomingDropMs: 500,
      bounceDelayMs: 140,
      bounceMs: 700,
    });
  });
});

describe('compact anatomy and typography', () => {
  test('uses exact recovered anchors and type metrics', () => {
    expect(COMPACT_CART_CONTENT).toEqual({
      paddingLeft: 12,
      paddingRight: 10,
      textBlockHeight: 28,
      textOpticalOffsetY: 0,
      titleFontSize: 13,
      titleLineHeight: 16,
      titleLetterSpacing: -0.18,
      itemFontSize: 10,
      itemLineHeight: 12,
      itemOpacity: 0.75,
      thumbnailRailWidth: 64,
      thumbnailFrameSize: 28.5,
      thumbnailImageSize: 26.5,
      thumbnailOverlap: 10.75,
      thumbnailFrameRadius: 6,
      thumbnailImageRadius: 5,
      thumbnailBorderWidth: 1,
      thumbnailChevronGap: 4,
      chevronSize: 12,
      chevronOpacity: 0.92,
    });
    expect(compactCartTextBlockHeight(1)).toBe(28);
    expect(compactCartTextBlockHeight(2)).toBe(56);
  });

  test('the offer bar renders only where its sentence renders (F-065)', async () => {
    const compactSource = await Bun.file(
      new URL('../CompactCartPill.tsx', import.meta.url)
    ).text();
    const expandedFile = Bun.file(new URL('../ExpandedCartPill.tsx', import.meta.url));
    expect(await expandedFile.exists()).toBe(true);
    const expandedSource = (await expandedFile.exists()) ? await expandedFile.text() : '';

    // Expanded carries the nudge, so it carries the bar the nudge explains.
    expect(expandedSource).toContain('<MultiSegmentProgress');
    expect(expandedSource).toContain('headline');
    // Compact has ~58 dp of text zone and cannot carry the nudge, so it renders no bar either.
    // This assertion is the inverse of the one it replaces: a bar with no legend is decoration,
    // and the compact capture spec reserved no bottom line for one. (Matching on the element,
    // not the word — the file's docblock names the component to explain its absence.)
    expect(compactSource).not.toContain('<MultiSegmentProgress');
    expect(compactSource).not.toContain('CART_PILL_PROGRESS');
    expect(compactSource).not.toContain('headline={');
  });


  test('renderers avoid implicit font padding and legacy divider anatomy', async () => {
    const compactSource = await Bun.file(
      new URL('../CompactCartPill.tsx', import.meta.url)
    ).text();
    const expandedSource = await Bun.file(
      new URL('../ExpandedCartPill.tsx', import.meta.url)
    ).text();
    const source = `${compactSource}\n${expandedSource}`;
    expect(source).toContain('includeFontPadding: false');
    expect(source).not.toContain('borderBottom');
    expect(source).not.toContain('justify-between');
  });
});

describe('placement and motion helpers', () => {
  test('cart route is hidden and category routes clear their surface', () => {
    expect(isCartRoute('/cart')).toBe(true);
    expect(isCartRoute('/category/fresh')).toBe(false);
    expect(cartPillBottomOffset('/category/fresh', 20)).toBe(32);
    expect(cartPillBottomOffset('/search', 20)).toBe(32);
    expect(cartPillBottomOffset('/', 20)).toBe(76);

    // The empty-cart pre-nudge band sits flush (no floating gap).
    expect(freeDeliveryStripBottomOffset('/', 20)).toBe(76);
    expect(freeDeliveryStripBottomOffset('/category/fresh', 20)).toBe(20);
    expect(freeDeliveryStripBottomOffset('/search', 20)).toBe(20);
    expect(shouldShowFreeDeliveryNudge('/search', 'hidden', 'idle')).toBe(true);
    expect(shouldShowFreeDeliveryNudge('/categories', 'hidden', 'idle')).toBe(true);
    expect(shouldShowFreeDeliveryNudge('/search', 'hidden', 'suggest')).toBe(false);
    expect(shouldShowFreeDeliveryNudge('/search', 'hidden', 'results')).toBe(false);
    expect(shouldShowFreeDeliveryNudge('/', 'hidden', 'idle')).toBe(false);
    expect(shouldShowFreeDeliveryNudge('/search', 'exiting', 'idle')).toBe(false);
    expect(shouldFinishHiddenExit('/cart', 'exiting')).toBe(true);
  });

  test('the pill is allowlisted to the bottom-bar tabs, search, and the PLPs', () => {
    expect(isPillShoppingRoute('/')).toBe(true);
    expect(isPillShoppingRoute('/categories')).toBe(true);
    expect(isPillShoppingRoute('/category/fresh')).toBe(true);
    expect(isPillShoppingRoute('/search')).toBe(true);
    expect(isPillShoppingRoute('/cart-address')).toBe(false);

    // F-074. Every destination the bottom bar treats as one of its own tabs must carry the
    // pill; `/reorder` — the one tab that exists to fill the cart — used to be the exception.
    for (const destination of ['/', '/categories', '/reorder'] as const) {
      expect(destinationTabRoute(destination)).not.toBeNull();
      expect(isPillShoppingRoute(destination)).toBe(true);
      expect(isPillHiddenRoute(destination)).toBe(false);
    }

    expect(isOnboardingRoute('/onboarding/login')).toBe(true);
    expect(isOnboardingRoute('/onboarding/notifications')).toBe(true);
    expect(isOnboardingRoute('/onboarding')).toBe(true);
    expect(isOnboardingRoute('/')).toBe(false);
    // A shopping route that merely starts with the same letters is not the flow.
    expect(isOnboardingRoute('/onboarding-tips')).toBe(false);

    expect(isPillHiddenRoute('/onboarding/map')).toBe(true);
    expect(isPillHiddenRoute('/cart')).toBe(true);
    expect(isPillHiddenRoute('/account')).toBe(true);
    expect(isPillHiddenRoute('/edit-account')).toBe(true);
    expect(isPillHiddenRoute('/profile-otp')).toBe(true);
    expect(isPillHiddenRoute('/settings')).toBe(true);
    expect(isPillHiddenRoute('/logout-options')).toBe(true);
    expect(isPillHiddenRoute('/cart-address')).toBe(true);
    expect(isPillHiddenRoute('/wishlist')).toBe(true);
    expect(isPillHiddenRoute('/')).toBe(false);
    expect(isPillHiddenRoute('/categories')).toBe(false);
    expect(isPillHiddenRoute('/category/fresh')).toBe(false);
    expect(isPillHiddenRoute('/search')).toBe(false);

    // Checkout and post-order surfaces own the bottom edge.
    expect(isPillHiddenRoute('/payment')).toBe(true);
    expect(isPillHiddenRoute('/order/order-1')).toBe(true);
    expect(isPillHiddenRoute('/orders-faq')).toBe(true);

    // Nothing is mounted on an onboarding route, so no exit animation can report back.
    expect(shouldFinishHiddenExit('/onboarding/login', 'exiting')).toBe(true);
    expect(shouldFinishHiddenExit('/onboarding/login', 'compact')).toBe(false);
    expect(shouldFinishHiddenExit('/', 'exiting')).toBe(false);
  });

  test('visibility intent remains restartable and reduced motion is immediate', () => {
    expect(cartPillVisibilityIntent('firstEntering', true, false)).toBe('enter');
    expect(cartPillVisibilityIntent('firstEntering', true, true)).toBe('resume');
    expect(cartPillVisibilityIntent('exiting', false, false)).toBe('exit');
    expect(cartPillVisibilityIntent('compact', false, false)).toBe('settled');
    expect(motionDuration(640, true)).toBe(0);
  });
});
