import { describe, expect, test } from 'bun:test';
import { tokens } from '../tokens';

/**
 * The blueprint↔token contract for shopping-loop motion.
 *
 * Drift D-3 (`_ux-pass-2026-08-05/report.md` §4.2) is the failure mode this guards: `plp.md`
 * referenced `tokens.motion.sortOpen` / `sortScaleIn` / `sortDismiss`, none of the three existed
 * in `tokens.ts`, and the sort surface therefore animated on whatever the bottom-sheet library
 * defaulted to. A missing token fails silently — nothing type-errors, the surface just runs on
 * someone else's number — so the only way to catch it is to assert the contract directly.
 *
 * Every row is a MEASURED runtime duration from
 * `docs/live/_evidence/anim/_ANIMATION-PARAMS.md`, replayed into the per-screen blueprint motion
 * table cited beside it. If one of these numbers changes, the blueprint changed first — or
 * someone rounded a captured value, which is the thing `00-FORMAT.md` exists to stop.
 */
const MEASURED: readonly (readonly [keyof typeof tokens.motion, number, string])[] = [
  ['routePush', 200, 'home.md:677, plp.md:559, search.md:553 — [E-MOTION]'],
  ['collectionRoutePush', 200, 'wishlist.md:563 — [E-MOTION], [E-MOTION-RAW]'],
  ['productPress', 50, 'plp.md:565 — [E-MOTION-RAW]'],
  ['listItemElevationFeedback', 120, 'wishlist.md:564 — [E-MOTION], [E-MOTION-RAW]'],
  ['homeTileElevation', 120, 'home.md:683 — [E-MOTION]'],
  ['homeGridOutline', 80, 'home.md:689 — [E-MOTION], [E-MOTION-RAW]'],
  ['filterSheet', 300, 'plp.md:561 — [E-MOTION-RAW]'],
  ['sortOpen', 200, 'plp.md:562 — [E-MOTION-RAW]'],
  ['sortScaleIn', 300, 'plp.md:563 — [E-MOTION-RAW]'],
  ['sortDismiss', 200, 'plp.md:564 — [E-MOTION-RAW]'],
  ['homeHintHalf', 400, 'home.md:678 — [E-MOTION], [E-MOTION-RAW]'],
  ['searchHintSwap', 400, 'search-results.md:703 — [E-MOTION-RAW]'],
  ['searchHintHalf', 400, 'wishlist.md:565 — [E-MOTION], [E-MOTION-RAW]'],
  ['pdpFlipTranslateIn', 300, 'pdp.md:689 — [E-MOTION-RAW]'],

  // --- Batch 9. Same contract, the rest of the declared surface. Most of these have no
  // consumer yet (the screen is unbuilt, or the blueprint gates the target); that is exactly
  // when a missing/retimed token is hardest to notice, so they are pinned here first.
  ['accountChevron', 200, 'account.md:448, :874 — [E-MOTION-HEADER], tween(200, LinearEasing)'],
  ['accountChevronCollapsed', 0, 'account.md:449 — [E-MOTION-HEADER], animateFloat target (deg)'],
  ['accountChevronExpanded', 180, 'account.md:450 — [E-MOTION-HEADER], animateFloat target (deg)'],
  ['accountScreen', 600, 'account.md:451, :876-877 — [E-MOTION-SCREEN], four literal tweens'],

  ['addressSelectorShimmer', 2000, 'address-selector.md:496, :942 — [E-APK-SHIMMER], [E-MOTION]'],

  ['cartAddBounceMs', 400, 'cart.md:1118 — [E-CSS-BOUNCE-_1fb2p], [E-MOTION]'],
  ['cartAddBounceIterations', 20, 'cart.md:1119 — [E-CSS-BOUNCE-_1fb2p]'],
  ['cartBadgeShimmerMs', 2500, 'cart.md:1123 — [E-MOTION]'],
  ['cartBadgeShimmerDelayMs', 1000, 'cart.md:1124 — [E-MOTION]'],

  ['orderSkeletonPulseMs', 1200, 'order-details.md:480, :825 — [E-ORDER-CSS], [E-TRACK-CSS]'],
  ['orderTrackingEnterMs', 500, 'order-details.md:481, :826 — [E-TRACK-CSS], [E-MOTION]'],

  ['refundsScrimIn', 300, 'refunds.md:814 — [E-CSS-STATUS:.jPeuY], [E-MOTION]'],
  ['refundsHalfCardIn', 100, 'refunds.md:815 — [E-CSS-STATUS:._1q42v]'],
  ['refundsHalfCardOut', 100, 'refunds.md:816 — [E-CSS-STATUS:._1avMA]'],
  ['refundsNudge', 1000, 'refunds.md:817 — [E-CSS-STATUS:.W2MNt/._9z2uH]'],
  ['refundsShimmer', 2000, 'refunds.md:818 — [E-CSS-STATUS:._3SX3P], [E-MOTION]'],
  ['refundsSpinner', 1000, 'refunds.md:819 — [E-CSS-STATUS:ONnfB], [E-MOTION]'],

  ['addressShimmerDelay', 0, 'saved-address.md:876 — [E-COMPOSE-SHIMMER], tween delay'],
  ['addressShimmerBrushAlpha', 0.5, 'saved-address.md:877 — [E-COMPOSE-SHIMMER], g1.a call-site alpha'],
  ['addressShimmerBrushOrigin', 10, 'saved-address.md:878 — [E-COMPOSE-SHIMMER], 10 x 10 brush origin'],
  ['addressFormVisibility', 300, 'saved-address.md:881 — AddressFormScreenKt.java:258, [E-FORM-VISIBILITY]'],
  ['addressFormPhotoSharedEnter', 200, 'saved-address.md:882 — buildingPhoto/b0.java:790, [E-FORM-PHOTO]'],
  ['addressFormPhotoSharedExit', 0, 'saved-address.md:883 — buildingPhoto/b0.java:790, [E-FORM-PHOTO]'],
  ['addressFormContentSwap', 300, 'saved-address.md:884 — buildingPhoto/u.java:23, [E-FORM-PHOTO]'],
  ['addressVoiceShimmer', 3000, 'saved-address.md:885 — voice/i.java:246, [E-FORM-VOICE]'],
  ['addressAccountExpandStiffness', 400, 'saved-address.md:886 — formV2/ui/c0.java:217, [E-FORM-EXPAND]'],
  ['addressAccountExpandDampingRatio', 0.75, 'saved-address.md:887 — formV2/ui/c0.java:217, [E-FORM-EXPAND]'],
  ['addressAccountExpandMass', 1, 'saved-address.md:888 — [E-COMPOSE-DEFAULT]'],
  ['addressAccountExpandDamping', 30, 'saved-address.md:889 — derived 2 x 0.75 x sqrt(400 x 1)'],

  ['shimmerLoop', 1500, 'wishlist.md:566, :1137 — [E-MOTION], [E-MOTION-RAW]'],
  ['cartPreNudgeSlide', 1000, 'wishlist.md:567, :1160 — [E-MOTION], [E-MOTION-RAW]'],
  ['cartHideSlide', 500, 'wishlist.md:568, :1161 — [E-MOTION], [E-MOTION-RAW]'],
] as const;

// `tokens` is `as const`, so `tokens.motion[name]` is a union of literal types (including
// `false` and the shared cubic tuple) that a plain `number` can never be assigned to. Read
// through a widened view so the table below can hold ordinary numbers.
const durations: Record<string, unknown> = tokens.motion;

describe('shopping-loop motion tokens', () => {
  test.each(MEASURED)('%s carries its measured duration (%p ms)', (name, ms) => {
    expect(durations[name]).toBe(ms);
  });

  test('D-3: the three sort tokens the PLP blueprint references all exist', () => {
    // The literal filed defect. `plp.md:539-541` names these; none was present.
    for (const name of ['sortOpen', 'sortScaleIn', 'sortDismiss'] as const) {
      expect(tokens.motion[name]).toBeGreaterThan(0);
    }
  });

  test('the hint cross-fade is one measured fact under three asserted names', () => {
    // home.md, search-results.md and wishlist.md each name the same 400 ms half for their own
    // surface. They must not drift apart — a change to one is a change to all three.
    expect(tokens.motion.searchHintSwap).toBe(tokens.motion.homeHintHalf);
    expect(tokens.motion.searchHintHalf).toBe(tokens.motion.homeHintHalf);
  });

  test('the collection push is the same measured push as every other route', () => {
    expect(tokens.motion.collectionRoutePush).toBe(tokens.motion.routePush);
  });

  test('F-121: the product sheet morph is no longer the invented 600 ms', () => {
    // Measured on device at 617 ms open / 655 ms close before the fix. The replacement is the
    // reference's own present translation track, not a nicer-feeling round number.
    expect(tokens.motion.pdpFlipTranslateIn).toBeLessThan(600);
  });

  test('the platform FastOutSlowIn cubic is one curve under two blueprints’ names', () => {
    // account.md §F.2 and saved-address.md §F.3 each name Compose's default easing for their
    // own screen. It is the same platform constant; splitting them would mean one screen quietly
    // running a different curve from the other.
    expect(tokens.motion.accountFastOutSlowIn).toEqual(tokens.motion.addressFastOutSlowInCubic);
    expect(tokens.motion.accountFastOutSlowIn).toEqual([0.4, 0, 0.2, 1]);
  });

  test('the 2000 ms Compose shimmer is one measurement under two names', () => {
    // saved-address.md §F.3 (`addressLoaderShimmer`) and address-selector.md §F.2
    // (`addressSelectorShimmer`) both recovered the same infinite-transition tween.
    expect(tokens.motion.addressSelectorShimmer).toBe(tokens.motion.addressLoaderShimmer);
  });

  test('the 1500 ms shimmer loop is one measurement under two names', () => {
    // wishlist.md §F.5 and the categories blueprint recovered the same shimmer animator.
    expect(tokens.motion.shimmerLoop).toBe(tokens.motion.categoriesShimmerLoop);
  });

  test('refunds and cart read the same hashed mobile-web classes, so they cannot drift', () => {
    // `.jPeuY` is the scrim in both blueprints; `._1q42v` is the half-card/dialog scale-in in
    // both. Same stylesheet, same measurement — two names is a naming fact, not two numbers.
    expect(tokens.motion.refundsScrimIn).toBe(tokens.motion.cartScrim);
    expect(tokens.motion.refundsHalfCardIn).toBe(tokens.motion.cartDialogScaleIn);
    expect(tokens.motion.refundsHalfCardOut).toBe(tokens.motion.cartDialogScaleOut);
  });

  test('the 1200 ms skeleton pulse is one mobile-web measurement under two names', () => {
    expect(tokens.motion.orderSkeletonPulseMs).toBe(tokens.motion.cartSkeletonPulse);
  });

  test('derived spring damping stays the conversion, not a typed-in number', () => {
    // Compose records a damping RATIO; Reanimated wants a damping COEFFICIENT. Both blueprints
    // state the conversion explicitly (address-selector.md §F.2, saved-address.md:889), so the
    // arithmetic is asserted rather than trusted — a hand-edited stiffness would otherwise leave
    // a stale damping behind and silently change the spring.
    const { stiffness, mass, damping } = tokens.motion.composeDefaultSpring;
    // Compose default spring: damping ratio 1 (critically damped).
    expect(damping).toBeCloseTo(2 * 1 * Math.sqrt(stiffness * mass), 2);

    expect(tokens.motion.addressAccountExpandDamping).toBeCloseTo(
      2 *
        tokens.motion.addressAccountExpandDampingRatio *
        Math.sqrt(
          tokens.motion.addressAccountExpandStiffness * tokens.motion.addressAccountExpandMass
        ),
      6
    );
  });

  test('press feedback is timed, never scaled — no invented target rides along', () => {
    // plp.md §F.5 and wishlist.md §F.3 both recovered a duration but no target, and both
    // forbid inventing one. `motionScale` must therefore gain no product/list press entry:
    // the surfaces reuse `opacity.pressed`, the already-verified shared treatment.
    expect(Object.keys(tokens.motionScale)).toEqual(['homeBottomTabPressed']);
    expect(tokens.opacity.pressed).toBeLessThan(1);
  });
});

/**
 * The two batch-9 tokens that reached a real surface. A token that IS consumed can regress in a
 * way the value table above cannot see — someone edits the component back to a literal and the
 * table still passes — so the consumer is asserted separately.
 */
describe('batch 9 — the wired consumers', () => {
  test('the cart pill’s exit slide is the measured hide track, not an authored 500', async () => {
    const { CART_PILL_MOTION } = await import('../../components/cart-pill/cartPillMotion');
    expect(CART_PILL_MOTION.exitMs).toBe(tokens.motion.cartHideSlide);

    const source = await Bun.file(
      new URL('../../components/cart-pill/cartPillMotion.ts', import.meta.url)
    ).text();
    expect(source).toContain('tokens.motion.cartHideSlide');
  });

  test('the order tracking hero enters on the measured fade', async () => {
    const route = await Bun.file(
      new URL('../../../app/order/[id].tsx', import.meta.url)
    ).text();
    expect(route).toContain('tokens.motion.orderTrackingEnterMs');
    // `[E-TRACK-CSS]` recovered `ease-in`; nothing authorizes a different curve here.
    expect(route).toContain('Easing.in(Easing.ease)');
  });
});
