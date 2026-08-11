import { useEffect } from 'react';
import Animated, {
  cancelAnimation,
  interpolateColor,
  useAnimatedStyle,
  useDerivedValue,
  withSpring,
  withTiming,
} from 'react-native-reanimated';
import { tokens } from '../../theme/tokens';

interface MiniToggleProps {
  value: boolean;
}

/**
 * A 28 x 16 dp switch. Never use RN's `<Switch>` here — it is far bigger and
 * platform-skinned. Presentational only: the pressable is the row around it.
 */
export function MiniToggle({ value }: MiniToggleProps) {
  const on = useDerivedValue(() => withTiming(value ? 1 : 0, { duration: 160 }), [value]);
  const thumbX = useDerivedValue(
    () => withSpring(value ? 12 : 0, { damping: 16, stiffness: 300 }),
    [value]
  );

  useEffect(() => {
    return () => {
      cancelAnimation(on);
      cancelAnimation(thumbX);
    };
  }, [on, thumbX]);

  const trackStyle = useAnimatedStyle(() => ({
    backgroundColor: interpolateColor(
      on.value,
      [0, 1],
      [tokens.color.hairline, tokens.color.primary]
    ),
  }));
  const thumbStyle = useAnimatedStyle(() => ({
    transform: [{ translateX: thumbX.value }],
  }));

  return (
    <Animated.View
      style={[
        { width: 28, height: 16, borderRadius: 8, justifyContent: 'center' },
        trackStyle,
      ]}
    >
      <Animated.View
        style={[
          {
            width: 12,
            height: 12,
            borderRadius: 6,
            marginLeft: 2, // 2 dp inset; travel is 28 − 12 − 2·2 = 12
            backgroundColor: tokens.color.surface,
          },
          thumbStyle,
        ]}
      />
    </Animated.View>
  );
}
