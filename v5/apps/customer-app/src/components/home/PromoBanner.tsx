import { Pressable, Text, View } from 'react-native';
import { LinearGradient } from 'expo-linear-gradient';
import { hapticTap } from '../../lib/haptics';
import { tokens } from '../../theme/tokens';

interface PromoBannerProps {
  headline: string;
  width: number;
  height: number;
  /** Optional kicker line above the headline (e.g. "Get ready for the ultimate kickoff"). */
  kicker?: string;
  /** L→R gradient stops; defaults to the pale-mint placeholder tint. */
  colors?: readonly [string, string];
  /** Headline/kicker color; defaults to teal for the mint placeholder. */
  textColor?: string;
  /** Server-authored alt text. Falls back to the headline, which is all the wire used to carry. */
  accessibilityLabel?: string;
  /** `action.text`, drawn as the banner's visible affordance. Never its own target — see below. */
  ctaText?: string;
  onPress?: () => void;
}

/**
 * Value-banner placeholder (W3-10): the correct frame (screen−32 × ~16:9, r16) with a
 * bold headline and optional kicker over a L→R gradient tint. Full illustrated creative
 * (Football Fever, Californian Almond) is licensed art the image analyst owns — this is
 * a theme-matched stand-in (navy for the football banner, orange for best-price), not a
 * recreation of it.
 */
export function PromoBanner({
  headline,
  width,
  height,
  kicker,
  colors = [tokens.color.freshSkin, tokens.color.surface],
  textColor = tokens.color.teal,
  accessibilityLabel,
  ctaText,
  onPress,
}: PromoBannerProps) {
  const content = (
    <LinearGradient
      colors={colors}
      start={{ x: 0, y: 0 }}
      end={{ x: 1, y: 0 }}
      style={{
        width,
        height,
        borderRadius: tokens.radius.card,
        justifyContent: 'center',
        paddingHorizontal: tokens.space.bannerContent,
      }}
    >
      <View style={{ maxWidth: tokens.media.bannerTextMaxWidth }}>
        {kicker && (
          <Text
            className="font-figMed"
            style={{
              fontSize: tokens.type.bannerKicker.size,
              lineHeight: tokens.type.bannerKicker.lh,
              color: textColor,
              opacity: 0.85,
              marginBottom: tokens.space.stateGap / 2,
            }}
          >
            {kicker}
          </Text>
        )}
        <Text
          className="font-figBold"
          style={{
            fontSize: tokens.type.bannerTitle.size,
            lineHeight: tokens.type.bannerTitle.lh,
            color: textColor,
          }}
        >
          {headline}
        </Text>
        {/* The whole slab is the tap target and always was; what it lacked was anything drawn to
            say so, which is F-040's "no visible tap affordance". A View, not a Pressable, and
            hidden from the a11y tree: the banner stays exactly one accessible button. Its fill is
            the headline colour over the gradient's own start stop, so it inherits whatever colour
            roles the server sent instead of naming a second palette. */}
        {onPress && ctaText ? (
          <View
            accessible={false}
            importantForAccessibility="no-hide-descendants"
            style={{
              alignSelf: 'flex-start',
              marginTop: tokens.space.stateGap,
              paddingHorizontal: tokens.space.bannerContent * 0.7,
              paddingVertical: tokens.space.stateGap / 2,
              borderRadius: tokens.radius.pill,
              backgroundColor: textColor,
            }}
          >
            <Text
              className="font-figSemi"
              numberOfLines={1}
              style={{
                fontSize: tokens.type.bannerKicker.size,
                lineHeight: tokens.type.bannerKicker.lh,
                color: colors[0],
              }}
            >
              {ctaText}
            </Text>
          </View>
        ) : null}
      </View>
    </LinearGradient>
  );

  if (!onPress) return content;

  return (
    <Pressable
      accessibilityRole="button"
      accessibilityLabel={accessibilityLabel ?? headline}
      onPress={() => {
        hapticTap();
        onPress();
      }}
    >
      {content}
    </Pressable>
  );
}
