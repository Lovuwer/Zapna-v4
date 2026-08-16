import { useEffect } from 'react';
import { View, type StyleProp, type ViewStyle } from 'react-native';
import Animated, {
  type AnimatedStyle,
  cancelAnimation,
  useAnimatedStyle,
  useReducedMotion,
  useSharedValue,
  withRepeat,
  withTiming,
} from 'react-native-reanimated';

import { tokens } from '../../theme/tokens';

interface SkeletonBlockProps {
  style: StyleProp<ViewStyle>;
  animatedStyle: AnimatedStyle<ViewStyle>;
}

function SkeletonBlock({ style, animatedStyle }: SkeletonBlockProps) {
  return (
    <Animated.View
      accessibilityElementsHidden
      importantForAccessibility="no-hide-descendants"
      style={[
        {
          backgroundColor: tokens.color.disabled,
          borderRadius: tokens.radius.tile,
        },
        style,
        animatedStyle,
      ]}
    />
  );
}

/** Stable Cart geometry with one UI-thread pulse and one semantic loading announcement. */
export function CartSkeleton() {
  const reduceMotion = useReducedMotion();
  const opacity = useSharedValue<number>(tokens.opacity.skeletonMin);

  useEffect(() => {
    if (reduceMotion) {
      cancelAnimation(opacity);
      opacity.value = tokens.opacity.skeletonMin;
      return;
    }
    opacity.value = withRepeat(
      withTiming(tokens.opacity.skeletonMax, {
        duration: tokens.motion.cartSkeletonPulse / 2,
      }),
      tokens.motion.repeatForever,
      true
    );
    return () => cancelAnimation(opacity);
  }, [opacity, reduceMotion]);

  const animatedStyle = useAnimatedStyle(() => ({ opacity: opacity.value }));

  return (
    <View
      accessibilityRole="progressbar"
      accessibilityLabel="Loading your cart"
      style={{
        flex: 1,
        paddingHorizontal: tokens.space.cartEdge,
        paddingTop: tokens.space.cartSectionGap,
        gap: tokens.space.cartSectionGap,
      }}
    >
      <View
        style={{
          backgroundColor: tokens.color.surface,
          borderRadius: tokens.radius.card,
          padding: tokens.space.cartEdge,
          gap: tokens.space.cartStoreHeaderBottom,
        }}
      >
        <SkeletonBlock
          animatedStyle={animatedStyle}
          style={{
            width: '100%',
            height:
              tokens.size.cartItemImage +
              tokens.space.cartStoreHeaderBottom * 2,
          }}
        />
      </View>
      <SkeletonBlock
        animatedStyle={animatedStyle}
        style={{
          width: '100%',
          height: tokens.size.cartFooterSummary,
          borderRadius: tokens.radius.card,
        }}
      />
    </View>
  );
}
