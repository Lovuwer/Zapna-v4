import { Text, View } from 'react-native';
import { LinearGradient } from 'expo-linear-gradient';
import Animated, { FadeIn } from 'react-native-reanimated';
import type { OfferTitle } from '../../api/offer';
import { semanticFonts, tokens } from '../../theme/tokens';

// Replica of the crouton "pre-nudge" band (im_ck_cart_crouton_v2 preNudgeText):
// 16dp top radii, 8dp padding, body3-medium ink text. Shown while the cart is empty.

interface FreeDeliveryStripProps {
  /** Absolute offset from the screen bottom (flush against the tab bar / bottom edge). */
  bottom: number;
  reducedMotion: boolean;
  title: OfferTitle;
}

export function FreeDeliveryStrip({ bottom, reducedMotion, title }: FreeDeliveryStripProps) {
  return (
    <Animated.View
      entering={reducedMotion ? undefined : FadeIn.duration(220)}
      pointerEvents="none"
      style={{
        position: 'absolute',
        left: 0,
        right: 0,
        bottom,
        zIndex: 100,
        elevation: 4,
        borderTopLeftRadius: tokens.radius.freeDeliveryStripTop,
        borderTopRightRadius: tokens.radius.freeDeliveryStripTop,
        overflow: 'hidden',
        backgroundColor: tokens.color.surface,
      }}
    >
      <LinearGradient
        colors={[
          tokens.color.freeDeliveryEdge,
          tokens.color.freeDeliveryCenter,
          tokens.color.freeDeliveryEdge,
        ]}
        locations={[0, 0.5, 1]}
        start={{ x: 0, y: 0.5 }}
        end={{ x: 1, y: 0.5 }}
      >
        <View
          style={{
            paddingVertical: tokens.space.freeDeliveryStripInset,
            paddingHorizontal: tokens.space.feedEdge,
          }}
        >
          <Text
            accessibilityLabel={title.text}
            style={{
              color: tokens.color.ink,
              fontFamily: semanticFonts.medium,
              fontSize: tokens.type.body3.size,
              lineHeight: tokens.type.body3.lh,
              letterSpacing: tokens.type.body3.ls,
              textAlign: 'center',
              includeFontPadding: false,
            }}
          >{title.text}</Text>
        </View>
      </LinearGradient>
    </Animated.View>
  );
}
