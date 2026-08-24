import { useEffect } from 'react';
import { Pressable, Text } from 'react-native';
import Animated, {
  cancelAnimation,
  interpolateColor,
  useAnimatedStyle,
  useSharedValue,
  withTiming,
} from 'react-native-reanimated';
import { hapticTap } from '../../../lib/haptics';
import { tokens } from '../../../theme/tokens';

/** rgba(255,255,255,0.20) over the chrome field — the pressed twin of `color.skipFill`
 *  (0.12). A white scrim, because a black one over near-black does nothing. Local because
 *  it is the only pressed-scrim in the app; promote it to a token if a second surface
 *  ever needs it. */
const PRESSED = '#464649';
/** APK chalkAlpha92 — the label is 92% white, never pure white. */
const LABEL = 'rgba(255,255,255,0.92)';

const AnimatedPressable = Animated.createAnimatedComponent(Pressable);

interface SkipPillProps {
  onPress: () => void;
}

/**
 * Top-right escape from *authentication* only — it still lands on the location screen,
 * never on the tabs (blueprint C14). A rounded rect at r16, not a stadium (C3).
 */
export function SkipPill({ onPress }: SkipPillProps) {
  const press = useSharedValue(0);

  useEffect(() => () => cancelAnimation(press), [press]);

  const style = useAnimatedStyle(() => ({
    backgroundColor: interpolateColor(press.value, [0, 1], [tokens.color.skipFill, PRESSED]),
    transform: [{ scale: 1 - press.value * 0.04 }], // → 0.96
  }));

  return (
    <AnimatedPressable
      accessibilityRole="button"
      accessibilityLabel="Skip"
      hitSlop={8}
      onPressIn={() => {
        press.value = withTiming(1, { duration: 90 });
      }}
      onPressOut={() => {
        press.value = withTiming(0, { duration: 90 });
      }}
      onPress={() => {
        hapticTap();
        onPress();
      }}
      style={[{ borderRadius: 16, paddingHorizontal: 16, paddingVertical: 8 }, style]}
    >
      <Text
        className="font-figBold"
        style={{ fontSize: 14, lineHeight: 17, color: LABEL, includeFontPadding: false }}
      >
        Skip
      </Text>
    </AnimatedPressable>
  );
}
