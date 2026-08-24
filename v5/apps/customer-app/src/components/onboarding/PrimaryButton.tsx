import { useEffect } from 'react';
import { Pressable, Text, type StyleProp, type ViewStyle } from 'react-native';
import Animated, {
  cancelAnimation,
  interpolateColor,
  useAnimatedStyle,
  useSharedValue,
  withTiming,
} from 'react-native-reanimated';
import { hapticConfirm } from '../../lib/haptics';
import { tokens } from '../../theme/tokens';

interface PrimaryButtonProps {
  label: string;
  onPress: () => void;
  disabled?: boolean;
  /** Dim + block presses while an OS dialog is up. Keeps the label — no spinner. */
  busy?: boolean;
  /** Auth can use the source's lighter disabled fill without forking the CTA component. */
  disabledBackgroundColor?: string;
  disabledLabelColor?: string;
  style?: StyleProp<ViewStyle>;
  testID?: string;
}

const AnimatedPressable = Animated.createAnimatedComponent(Pressable);

/**
 * The one 54 dp amber CTA in the app (login, notifications, map confirm). No elevation,
 * no border, no ripple — the source disables ripple everywhere and scales down instead.
 */
export function PrimaryButton({
  label,
  onPress,
  disabled,
  busy,
  disabledBackgroundColor,
  disabledLabelColor,
  style,
  testID,
}: PrimaryButtonProps) {
  const press = useSharedValue(0);
  const enabled = useSharedValue(disabled ? 0 : 1);
  const blocked = Boolean(disabled || busy);

  useEffect(() => () => cancelAnimation(press), [press]);

  useEffect(() => {
    enabled.value = withTiming(disabled ? 0 : 1, { duration: 180 });
  }, [disabled, enabled]);

  const pressStyle = useAnimatedStyle(() => ({
    transform: [{ scale: 1 - press.value * 0.03 }], // → 0.97
    opacity: 1 - press.value * 0.08, // → 0.92
  }));

  const fillStyle = useAnimatedStyle(() => ({
    backgroundColor: interpolateColor(
      enabled.value,
      [0, 1],
      [disabledBackgroundColor ?? tokens.color.disabled, tokens.color.primary]
    ),
  }));

  return (
    <AnimatedPressable
      accessible
      accessibilityRole="button"
      accessibilityLabel={label}
      accessibilityState={{ disabled: blocked }}
      testID={testID}
      disabled={blocked}
      onPressIn={() => {
        press.value = withTiming(1, { duration: 90 });
      }}
      onPressOut={() => {
        press.value = withTiming(0, { duration: 140 });
      }}
      onPress={() => {
        hapticConfirm();
        onPress();
      }}
      className="items-center justify-center rounded-btn"
      style={[
        {
          height: tokens.size.cta,
          // `busy` keeps the amber (an OS dialog is up, the button is only parked);
          // only a truly disabled button goes grey.
          opacity: busy ? 0.7 : 1,
        },
        fillStyle,
        style,
        blocked ? undefined : pressStyle,
      ]}
    >
      <Text
        className="font-figBold"
        style={{
          fontSize: tokens.type.cta.size,
          lineHeight: tokens.type.cta.lh,
          letterSpacing: tokens.type.cta.ls,
          // An enabled button is a `primary` fill, so its label must be `onPrimary`.
          // White on amber is 2.36:1. The disabled fill is grey and keeps a white label.
          color: disabled ? (disabledLabelColor ?? tokens.color.surface) : tokens.color.onPrimary,
          includeFontPadding: false,
        }}
      >
        {label}
      </Text>
    </AnimatedPressable>
  );
}
