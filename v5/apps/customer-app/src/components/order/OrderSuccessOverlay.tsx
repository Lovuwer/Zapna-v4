import { useEffect } from 'react';
import { StyleSheet, Text, View } from 'react-native';
import Svg, { Path } from 'react-native-svg';
import Animated, {
  Easing,
  runOnJS,
  useAnimatedProps,
  useAnimatedStyle,
  useReducedMotion,
  useSharedValue,
  withDelay,
  withSpring,
  withTiming,
} from 'react-native-reanimated';

import { hapticSuccess } from '../../lib/haptics';
import { tokens } from '../../theme/tokens';

const AnimatedPath = Animated.createAnimatedComponent(Path);

// Replica of the reference success animation (180dp green check dialog —
// exactly our `savings` token): circle springs in, the check strokes itself on,
// a ring ripples out, then the whole cover fades to reveal tracking underneath.
const CIRCLE = 96;
const CHECK_PATH = 'M28 50 L43 65 L69 35';
const CHECK_LEN = 66; // slightly over the true path length so the draw completes
const HOLD_MS = 2100;

interface OrderSuccessOverlayProps {
  /** Fired after the fade-out completes — unmount the overlay here. */
  onDone(): void;
}

export function OrderSuccessOverlay({ onDone }: OrderSuccessOverlayProps) {
  const reduce = useReducedMotion();

  const circleScale = useSharedValue(reduce ? 1 : 0);
  const checkProgress = useSharedValue(reduce ? 1 : 0);
  const ringScale = useSharedValue(1);
  const ringOpacity = useSharedValue(reduce ? 0 : 0.35);
  const textIn = useSharedValue(reduce ? 1 : 0);
  const cover = useSharedValue(1);

  useEffect(() => {
    if (!reduce) {
      circleScale.value = withDelay(120, withSpring(1, { damping: 13, stiffness: 190 }));
      checkProgress.value = withDelay(
        420,
        withTiming(1, { duration: 420, easing: Easing.out(Easing.cubic) }, (finished) => {
          if (finished) runOnJS(hapticSuccess)();
        })
      );
      ringScale.value = withDelay(760, withTiming(1.9, { duration: 650, easing: Easing.out(Easing.quad) }));
      ringOpacity.value = withDelay(760, withTiming(0, { duration: 650 }));
      textIn.value = withDelay(680, withTiming(1, { duration: 320, easing: Easing.out(Easing.cubic) }));
    } else {
      hapticSuccess();
    }
    cover.value = withDelay(
      reduce ? 1400 : HOLD_MS,
      withTiming(0, { duration: 320 }, (finished) => {
        if (finished) runOnJS(onDone)();
      })
    );
    // Intentionally mount-only: the celebration plays once.
    // eslint-disable-next-line react-hooks/exhaustive-deps
  }, []);

  const coverStyle = useAnimatedStyle(() => ({ opacity: cover.value }));
  const circleStyle = useAnimatedStyle(() => ({ transform: [{ scale: circleScale.value }] }));
  const ringStyle = useAnimatedStyle(() => ({
    opacity: ringOpacity.value,
    transform: [{ scale: ringScale.value }],
  }));
  const textStyle = useAnimatedStyle(() => ({
    opacity: textIn.value,
    transform: [{ translateY: (1 - textIn.value) * 14 }],
  }));
  const checkProps = useAnimatedProps(() => ({
    strokeDashoffset: CHECK_LEN * (1 - checkProgress.value),
  }));

  return (
    <Animated.View
      style={[StyleSheet.absoluteFill, { backgroundColor: tokens.color.surface, zIndex: 10 }, coverStyle]}
      className="items-center justify-center"
      pointerEvents="auto"
      accessibilityRole="alert"
      accessibilityLabel="Order placed"
    >
      <View className="items-center justify-center" style={{ width: CIRCLE * 2, height: CIRCLE * 2 }}>
        <Animated.View
          style={[
            {
              position: 'absolute',
              width: CIRCLE,
              height: CIRCLE,
              borderRadius: CIRCLE / 2,
              borderWidth: 3,
              borderColor: tokens.color.savings,
            },
            ringStyle,
          ]}
        />
        <Animated.View
          style={[
            {
              width: CIRCLE,
              height: CIRCLE,
              borderRadius: CIRCLE / 2,
              backgroundColor: tokens.color.savings,
              alignItems: 'center',
              justifyContent: 'center',
            },
            circleStyle,
          ]}
        >
          <Svg width={CIRCLE} height={CIRCLE} viewBox="0 0 96 96">
            <AnimatedPath
              d={CHECK_PATH}
              stroke={tokens.color.surface}
              strokeWidth={8}
              strokeLinecap="round"
              strokeLinejoin="round"
              fill="none"
              strokeDasharray={CHECK_LEN}
              animatedProps={checkProps}
            />
          </Svg>
        </Animated.View>
      </View>

      <Animated.View style={textStyle} className="items-center px-8">
        <Text className="font-figBold text-ink" style={{ fontSize: 22, marginTop: 8 }}>
          Order placed!
        </Text>
        <Text className="font-fig text-ink2 text-sm text-center mt-2">
          Sit tight — we&apos;re getting it ready.
        </Text>
      </Animated.View>
    </Animated.View>
  );
}
