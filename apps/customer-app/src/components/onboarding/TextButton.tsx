import { useEffect } from 'react';
import { Pressable, Text, type StyleProp, type ViewStyle } from 'react-native';
import Animated, {
  cancelAnimation,
  useAnimatedStyle,
  useSharedValue,
  withTiming,
} from 'react-native-reanimated';
import { hapticTap } from '../../lib/haptics';
import { tokens } from '../../theme/tokens';

interface TextButtonProps {
  label: string;
  onPress: () => void;
  style?: StyleProp<ViewStyle>;
}

const AnimatedPressable = Animated.createAnimatedComponent(Pressable);

const PAD = 8;
const LINE_HEIGHT = 19;
/**
 * The box stays 35 dp: the login sheet's height is a measured sum that counts this button at
 * exactly that, so the 44 dp floor is bought with slop rather than a taller button (F-003).
 */
const SLOP = (tokens.size.control - (LINE_HEIGHT + PAD * 2)) / 2;

/** Borderless secondary action — "Log in with phone number". Padding only, no height. */
export function TextButton({ label, onPress, style }: TextButtonProps) {
  const press = useSharedValue(0);

  useEffect(() => () => cancelAnimation(press), [press]);

  const animatedStyle = useAnimatedStyle(() => ({ opacity: 1 - press.value * 0.4 })); // → 0.6

  return (
    <AnimatedPressable
      accessibilityRole="button"
      hitSlop={SLOP}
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
      className="items-center justify-center"
      style={[{ padding: PAD }, style, animatedStyle]}
    >
      <Text
        className="font-figBold text-accentInk"
        style={{ fontSize: 16, lineHeight: LINE_HEIGHT, includeFontPadding: false }}
      >
        {label}
      </Text>
    </AnimatedPressable>
  );
}
