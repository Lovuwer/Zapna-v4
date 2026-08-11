import { useEffect } from 'react';
import { View, type StyleProp, type ViewStyle } from 'react-native';
import Animated, {
  cancelAnimation,
  useReducedMotion,
  useSharedValue,
  useAnimatedStyle,
  withRepeat,
  withTiming,
} from 'react-native-reanimated';
import { tokens } from '../../theme/tokens';

interface SkeletonProps {
  className?: string;
  style?: StyleProp<ViewStyle>;
  duration?: number;
}

export function Skeleton({ className, style, duration = tokens.motion.skeletonPulse }: SkeletonProps) {
  const reducedMotion = useReducedMotion();
  const opacity = useSharedValue<number>(tokens.opacity.skeletonMin);

  useEffect(() => {
    if (reducedMotion) {
      cancelAnimation(opacity);
      opacity.value = tokens.opacity.skeletonMax;
      return;
    }

    opacity.value = withRepeat(
      withTiming(tokens.opacity.skeletonMax, { duration }),
      tokens.motion.repeatForever,
      true,
    );

    return () => cancelAnimation(opacity);
  }, [duration, opacity, reducedMotion]);

  const animatedStyle = useAnimatedStyle(() => ({ opacity: opacity.value }));

  // NativeWind only interops RN core components, not reanimated's Animated.View,
  // so className goes on a plain outer View (caller sizing) and the pulsing fill
  // is a style object on the inner Animated.View using theme tokens directly.
  //
  // F-064: the fill was `grouped` (#F0F0F5). At the pulse trough (`opacity.skeletonMin`, 0.4)
  // that composites to #F9F9FB over white — 1.05:1, sampled straight off the boot capture.
  // A skeleton that cannot be seen says nothing, and the pulse had nothing to pulse between.
  // `disabled` (#D6D6DB) is the recovered DLS placeholder/disabled fill and is semantically
  // the right role for a placeholder block; it takes the trough to ~1.16:1 and the peak to
  // ~1.47:1 without darkening into something that reads as real content.
  return (
    <View
      accessibilityElementsHidden
      importantForAccessibility="no-hide-descendants"
      className={className}
      style={style}
    >
      <Animated.View
        style={[
          { flex: 1, backgroundColor: tokens.color.disabled, borderRadius: tokens.radius.card },
          animatedStyle,
        ]}
      />
    </View>
  );
}
