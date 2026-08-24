import type { CartPillMode } from './cartPillMachine';
import type { CartMutation } from '../../store/cartMutation';
import { tokens } from '../../theme/tokens';

export const CART_PILL_LAYOUT = {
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
} as const;

export const CART_PILL_MOTION = {
  contentFadeMs: 140,
  contentDelayMs: 300,
  /**
   * The shell's hide slide. wishlist.md §F.6 records the shared cart's hide/root translationY
   * track at **500 ms** (`[E-MOTION]`, `[E-MOTION-RAW]`) and says to spend the token in the
   * shared cart component — this is that component, and `CartPillView`'s exit is the same
   * property (translateY) at the same duration. The number does not change; it stops being an
   * authored constant and starts carrying its measurement.
   */
  exitMs: tokens.motion.cartHideSlide,
  firstAddHoldMs: 6000,
  postNudgeDelayMs: 350,
  postNudgeHoldMs: 3000,
  progressMs: 300,
  offerDebounceMs: 50,
  pressMs: 150,
  basketAppearMs: 400,
  basketItemMs: 200,
  basketReceiveDelayMs: 100,
  basketReceiveMs: 400,
  firstAddShellDelayMs: 900,
  firstAddContentDelayMs: 1200,
  firstAddContentFadeMs: 400,
  firstAddEntryMs: 1600,
  shellAppearMs: 500,
  stackRepositionMs: 200,
  incomingScaleMs: 400,
  incomingDropDelayMs: 100,
  incomingDropMs: 500,
  bounceDelayMs: 140,
  bounceMs: 700,
  entrySpring: { stiffness: 240, damping: 12, mass: 1 },
  collapseSpring: { stiffness: 240, damping: 12, mass: 1 },
} as const;

export const CART_PILL_PROGRESS = {
  slotHeight: 15,
  trackHeight: 3,
  radius: 8,
  horizontalInset: 12,
  bottomInset: 2,
} as const;

export const motionDuration = (duration: number, reducedMotion: boolean): number =>
  reducedMotion ? 0 : duration;

export function shouldBounceForIncrement(
  mutation: CartMutation | undefined,
  consumedMutationId: number | undefined,
  initializingEntry = false
): boolean {
  return (
    !initializingEntry &&
    mutation?.type === 'increment' &&
    mutation.id !== consumedMutationId
  );
}

export function cartPillDimensions(width: number, fontScale: number) {
  const responsiveScale = Math.max(fontScale, 1);
  const scaleDelta = responsiveScale - 1;
  const fullWidth = Math.max(
    0,
    Math.min(
      CART_PILL_LAYOUT.expandedMaxWidth,
      width - CART_PILL_LAYOUT.expandedSideMargin * 2
    )
  );
  const accessibilityWidthExtra = Math.round(
    scaleDelta * CART_PILL_LAYOUT.compactAccessibilityWidthStep
  );
  const heightExtra = Math.round(
    scaleDelta * CART_PILL_LAYOUT.accessibilityHeightStep
  );

  return {
    fullWidth,
    compactWidth: Math.min(
      fullWidth,
      CART_PILL_LAYOUT.compactWidth + accessibilityWidthExtra
    ),
    fullHeight: CART_PILL_LAYOUT.shellHeight + heightExtra,
    compactHeight: CART_PILL_LAYOUT.shellHeight + heightExtra,
    compactRadius:
      CART_PILL_LAYOUT.shellRadius +
      scaleDelta * CART_PILL_LAYOUT.accessibilityRadiusStep,
  };
}

export type CartPillVisibilityIntent = 'enter' | 'resume' | 'exit' | 'settled';

export function cartPillVisibilityIntent(
  mode: CartPillMode,
  shouldEnter: boolean,
  resumeFromExit: boolean
): CartPillVisibilityIntent {
  if (mode === 'exiting') return 'exit';
  if (!shouldEnter) return 'settled';
  return resumeFromExit ? 'resume' : 'enter';
}
