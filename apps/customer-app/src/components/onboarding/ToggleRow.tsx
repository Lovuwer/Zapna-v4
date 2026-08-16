import { forwardRef, useEffect, useImperativeHandle } from 'react';
import { Pressable, Text } from 'react-native';
import Animated, {
  cancelAnimation,
  Easing,
  useAnimatedStyle,
  useSharedValue,
  withSequence,
  withTiming,
} from 'react-native-reanimated';
import { hapticTap } from '../../lib/haptics';
import { tokens } from '../../theme/tokens';
import { MiniToggle } from './MiniToggle';

interface ToggleRowProps {
  label: string;
  value: boolean;
  onPress: () => void;
  disabled?: boolean;
  testID?: string;
}

export interface ToggleRowHandle {
  /** Play the deny shake — the OS said no, so the row refuses and the toggle stays OFF. */
  shake(): void;
}

const AnimatedPressable = Animated.createAnimatedComponent(Pressable);
const step = (to: number) => withTiming(to, { duration: 60, easing: Easing.linear });

/**
 * The STATE-A "Turn on Location" control. The WHOLE 44 dp row is the pressable, not just
 * the toggle, and its content is a centred group — not left-aligned.
 */
export const ToggleRow = forwardRef<ToggleRowHandle, ToggleRowProps>(function ToggleRow(
  { label, value, onPress, disabled, testID },
  ref
) {
  const shift = useSharedValue(0);

  useEffect(() => () => cancelAnimation(shift), [shift]);

  useImperativeHandle(ref, () => ({
    shake: () => {
      shift.value = withSequence(step(3), step(-3), step(2), step(0));
    },
  }));

  const animatedStyle = useAnimatedStyle(() => ({
    transform: [{ translateX: shift.value }],
  }));

  return (
    <AnimatedPressable
      testID={testID}
      accessibilityLabel={label}
      accessibilityRole="switch"
      accessibilityState={{ checked: value, disabled: Boolean(disabled) }}
      disabled={disabled}
      onPress={() => {
        hapticTap();
        onPress();
      }}
      className="w-full flex-row items-center justify-center rounded-btn"
      style={[
        {
          gap: 8,
          height: tokens.size.control,
          borderWidth: 1,
          borderColor: tokens.color.hairline,
          backgroundColor: tokens.color.surface,
          opacity: disabled ? 0.7 : 1,
        },
        animatedStyle,
      ]}
    >
      <MiniToggle value={value} />
      <Text
        className="font-figBold"
        style={{
          fontSize: tokens.type.body3.size,
          lineHeight: tokens.type.body3.lh,
          color: tokens.color.inkMuted,
          includeFontPadding: false,
        }}
      >
        {label}
      </Text>
    </AnimatedPressable>
  );
});
