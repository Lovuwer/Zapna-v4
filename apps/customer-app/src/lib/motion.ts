import { useCallback, useEffect } from 'react';
import {
  Easing,
  cancelAnimation,
  useAnimatedStyle,
  useReducedMotion,
  useSharedValue,
  withTiming,
  type AnimatedStyle,
} from 'react-native-reanimated';
import { useBottomSheetTimingConfigs } from '@gorhom/bottom-sheet';
import { tokens } from '../theme/tokens';

/**
 * The curve every measured view animator runs on.
 *
 * `_ANIMATION-PARAMS.md` § Gaps records that `setInterpolator` was largely not intercepted, so
 * view-animator curves are the platform default `AccelerateDecelerate`; `Easing.inOut(Easing.sin)`
 * is its Reanimated representation, and plp.md §F.3 / home.md §F.2 both prescribe exactly that.
 * A nicer-looking cubic would be a fabricated curve — if a future frame trace disagrees, the
 * frame trace wins and this one constant moves.
 */
export const platformDefaultViewEasing = Easing.inOut(Easing.sin);

/**
 * The shared press treatment, run at a measured duration.
 *
 * The capture recovered a press *duration* for every tappable surface but never the property
 * target it drove — plp.md §F.5 ("the target scale was not captured; do not invent it") and
 * wishlist.md §F.3 ("do not invent scale, opacity, elevation, or shadow targets"). Both then say
 * to reuse the already-verified shared press treatment instead, which in this repo is
 * `tokens.opacity.pressed` — already shipped on the bottom bar and the feed error retry. So:
 * measured duration, repo-verified target, and deliberately no scale and no elevation.
 *
 * Runs on the UI thread (Fabric-safe, no `LayoutAnimation`) and collapses to an instant state
 * change when the OS asks for reduced motion.
 */
export function usePressFeedback(duration: number): {
  style: AnimatedStyle;
  onPressIn: () => void;
  onPressOut: () => void;
} {
  const reduceMotion = useReducedMotion();
  const opacity = useSharedValue<number>(1);

  // Cards unmount as they recycle out of a grid or rail — stop any in-flight fade so
  // Reanimated is not left driving a shared value on a gone view (matches AddStepper).
  useEffect(() => () => cancelAnimation(opacity), [opacity]);

  const fade = useCallback(
    (to: number) => {
      opacity.value = withTiming(to, {
        duration: reduceMotion ? 0 : duration,
        easing: platformDefaultViewEasing,
      });
    },
    [duration, opacity, reduceMotion]
  );

  const style = useAnimatedStyle(() => ({ opacity: opacity.value }));

  return {
    style,
    onPressIn: useCallback(() => fade(tokens.opacity.pressed), [fade]),
    onPressOut: useCallback(() => fade(1), [fade]),
  };
}

/**
 * Bottom-sheet present/dismiss timing at a measured duration — `tokens.motion.filterSheet`
 * (300 ms, plp.md §F.3), `tokens.motion.sortOpen` (200 ms, §F.4) or the PDP present track.
 * Without this every sheet ran on gorhom's library default, which is what drift D-3 filed.
 */
export function useSheetTiming(duration: number) {
  const reduceMotion = useReducedMotion();
  return useBottomSheetTimingConfigs({
    duration: reduceMotion ? 0 : duration,
    easing: platformDefaultViewEasing,
  });
}
