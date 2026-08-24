import { useEffect, type ReactNode } from 'react';
import { Pressable, Text, type StyleProp, type ViewStyle } from 'react-native';
import Animated, {
  cancelAnimation,
  interpolateColor,
  useAnimatedStyle,
  useSharedValue,
  withSpring,
  withTiming,
} from 'react-native-reanimated';
import { hapticTap } from '../../lib/haptics';
import { tokens } from '../../theme/tokens';

interface OutlinedChipProps {
  /** 20 dp box (16 dp for the map pill). */
  icon: ReactNode;
  label: string;
  onPress: () => void;
  /** Flex weight when in a row. The location chips use 0.53 / 0.47. */
  flex?: number;
  /** Map pill only. */
  minWidth?: number;
  /** Icon → label gap. 6 dp on the location chips, 8 dp on the map pill. */
  gap?: number;
  busy?: boolean;
  testID?: string;
  style?: StyleProp<ViewStyle>;
}

const AnimatedPressable = Animated.createAnimatedComponent(Pressable);

/** The pressed wash — DLS's outlined "header button" darkens its fill instead of rippling. */
const PRESS_BG = '#F7F7F9';

/** The 44 dp outlined chip: Use Current Location, Add New Address, and the map's pill. */
export function OutlinedChip({
  icon,
  label,
  onPress,
  flex,
  minWidth,
  gap = 6,
  busy,
  testID,
  style,
}: OutlinedChipProps) {
  const press = useSharedValue(0);

  useEffect(() => () => cancelAnimation(press), [press]);

  const animatedStyle = useAnimatedStyle(() => ({
    transform: [{ scale: 1 - press.value * 0.03 }], // → 0.97
    backgroundColor: interpolateColor(
      press.value,
      [0, 1],
      [tokens.color.surface, PRESS_BG]
    ),
  }));

  return (
    <AnimatedPressable
      accessibilityRole="button"
      accessibilityLabel={label}
      accessibilityState={{ disabled: Boolean(busy) }}
      disabled={busy}
      testID={testID}
      onPressIn={() => {
        press.value = withTiming(1, { duration: 90 });
      }}
      onPressOut={() => {
        press.value = withSpring(0, { damping: 20, stiffness: 320 });
      }}
      onPress={() => {
        hapticTap();
        onPress();
      }}
      className="flex-row items-center justify-center rounded-btn"
      style={[
        {
          flex,
          minWidth,
          gap,
          height: tokens.size.control,
          paddingHorizontal: 10,
          paddingVertical: 12,
          borderWidth: 1,
          borderColor: tokens.color.hairline,
          opacity: busy ? 0.7 : 1,
        },
        style,
        animatedStyle,
      ]}
    >
      {icon}
      <Text
        className="font-figBold"
        numberOfLines={1}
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
}
