import { Text } from 'react-native';
import Animated, {
  Easing,
  withDelay,
  withSpring,
  withTiming,
} from 'react-native-reanimated';
import { tokens } from '../../../theme/tokens';

/**
 * The signature moment of this screen is the badge *migrating* between rows, so the
 * entrance and exit live on the badge itself: the outgoing one shrinks away in 120 ms
 * while the incoming one springs in 60 ms later, and the two overlap.
 */
const enter = () => {
  'worklet';
  return {
    initialValues: { opacity: 0, transform: [{ scale: 0.85 }] },
    animations: {
      opacity: withDelay(60, withTiming(1, { duration: 140 })),
      transform: [
        { scale: withDelay(60, withSpring(1, { damping: 18, stiffness: 260, mass: 0.6 })) },
      ],
    },
  };
};

const exit = () => {
  'worklet';
  const timing = { duration: 120, easing: Easing.in(Easing.quad) };
  return {
    initialValues: { opacity: 1, transform: [{ scale: 1 }] },
    animations: {
      opacity: withTiming(0, timing),
      transform: [{ scale: withTiming(0.85, timing) }],
    },
  };
};

/** Rendered only on the selected saved address. Recent rows never show it. */
export function SelectedBadge() {
  return (
    <Animated.View
      entering={enter}
      exiting={exit}
      style={{
        marginLeft: 6,
        paddingHorizontal: 8,
        paddingVertical: 4,
        borderRadius: tokens.radius.tile,
        backgroundColor: tokens.color.selectedBg,
      }}
    >
      <Text
        className="font-figBold"
        style={{
          fontSize: tokens.type.caption.size,
          lineHeight: tokens.type.caption.lh,
          letterSpacing: tokens.type.caption.ls,
          // base-Light green1 — NOT the source app's accent green (blueprint C10).
          color: tokens.color.savings,
          includeFontPadding: false,
        }}
      >
        SELECTED
      </Text>
    </Animated.View>
  );
}
