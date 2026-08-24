import { useEffect, useRef } from 'react';
import { Text, View } from 'react-native';
import Animated, {
  Easing,
  FadeIn,
  FadeOut,
  Keyframe,
  LinearTransition,
  cancelAnimation,
  useAnimatedStyle,
  useSharedValue,
  withRepeat,
  withSpring,
  withTiming,
} from 'react-native-reanimated';
import { LinearGradient } from 'expo-linear-gradient';
import { tokens, withAlpha } from '../../../theme/tokens';
import { FloatingCard } from '../FloatingCard';
import { MapPinSmall } from '../icons';
import { WarningBox } from './WarningBox';
import { PrimaryButton } from '../PrimaryButton';

/**
 * The bottom card: a confirmation strip, the reverse-geocoded place (a shimmer skeleton
 * while the map is in motion), and — depending on how far in the camera is — either the
 * pink zoom warning or the confirm CTA.
 */

/**
 * F-021: this was a two-string carousel on a 1500 ms timer. It contradicted the screen it
 * sat on — half the time it asserted the address was settled while the pink box 200 px
 * below said it was not and the confirm button was absent — it swapped below the reading
 * floor for its own 41-character string, and it breached WCAG 2.2.2 (no pause, stop or
 * hide, running for as long as the screen is open).
 *
 * Both strings were true of *different states*, so the strip is now bound to state rather
 * than to a clock. It carries the confirmation; the warning box carries the instruction.
 * They are never on screen together, so the screen makes exactly one claim at a time —
 * which also retires the third, near-duplicate instruction string.
 */
const STRIP_COPY = 'Order will be delivered here';
/** The strip's one line of 14/18 text. */
const LINE_H = 18;

const CTA_LABEL = 'Confirm & proceed';
const CTA_PENDING = 'Locating…';

const SKELETON_W = 240;
const SWEEP_W = 120;

const placeIn = new Keyframe({
  0: { opacity: 0, transform: [{ translateY: 4 }] },
  100: { opacity: 1, transform: [{ translateY: 0 }], easing: Easing.out(Easing.cubic) },
}).duration(180);

const blockIn = new Keyframe({
  0: { opacity: 0, transform: [{ translateY: 6 }] },
  100: { opacity: 1, transform: [{ translateY: 0 }], easing: Easing.out(Easing.cubic) },
})
  .duration(180)
  .delay(60);

/** The confirmation strip — one line of 14/18 in an 18 dp window. */
function Strip() {
  return (
    <LinearGradient
      colors={[tokens.color.grouped, tokens.color.surface]}
      start={{ x: 0, y: 0 }}
      end={{ x: 1, y: 0 }}
      // 2 dp in from a 16 dp corner leaves a 14 dp arc — the strip clips to the card.
      style={{
        marginTop: 2,
        marginHorizontal: 2,
        borderTopLeftRadius: 14,
        borderTopRightRadius: 14,
        paddingHorizontal: 16,
        paddingVertical: 8,
      }}
    >
      <Text
        numberOfLines={1}
        style={{
          height: LINE_H,
          fontFamily: 'Figtree_500Medium',
          fontSize: tokens.type.body2.size,
          lineHeight: LINE_H,
          color: tokens.color.inkMuted,
          includeFontPadding: false,
        }}
      >
        {STRIP_COPY}
      </Text>
    </LinearGradient>
  );
}

/** Two grey bars under one white sweep — the sweep only reads where it crosses a bar. */
function PlaceSkeleton({ reduced }: { reduced: boolean }) {
  const x = useSharedValue(-SWEEP_W);

  useEffect(() => {
    if (reduced) return;
    x.value = withRepeat(withTiming(SKELETON_W, { duration: 1200, easing: Easing.linear }), -1);
    return () => cancelAnimation(x);
  }, [reduced, x]);

  const sweep = useAnimatedStyle(() => ({ transform: [{ translateX: x.value }] }));

  return (
    <View style={{ paddingLeft: 16, width: SKELETON_W + 16, overflow: 'hidden' }}>
      <View
        style={{ width: 120, height: 18, borderRadius: 5, backgroundColor: tokens.color.grouped }}
      />
      <View
        style={{
          marginTop: 6,
          width: 88,
          height: 12,
          borderRadius: 4,
          backgroundColor: tokens.color.grouped,
        }}
      />
      <Animated.View
        pointerEvents="none"
        style={[{ position: 'absolute', top: 0, bottom: 0, width: SWEEP_W }, sweep]}
      >
        <LinearGradient
          colors={[
            withAlpha(tokens.color.surface, 0),
            withAlpha(tokens.color.surface, 0.9),
            withAlpha(tokens.color.surface, 0),
          ]}
          start={{ x: 0, y: 0 }}
          end={{ x: 1, y: 0 }}
          style={{ flex: 1 }}
        />
      </Animated.View>
    </View>
  );
}

/** The CTA's first appearance gets one spring; the entering keyframe owns opacity/offset. */
function ConfirmSlot({
  loading,
  onConfirm,
  reduced,
}: {
  loading: boolean;
  onConfirm: () => void;
  reduced: boolean;
}) {
  const scale = useSharedValue(reduced ? 1 : 0.96);

  useEffect(() => {
    if (reduced) return;
    scale.value = withSpring(1, { damping: 15, stiffness: 300 });
  }, [reduced, scale]);

  const style = useAnimatedStyle(() => ({ transform: [{ scale: scale.value }] }));

  return (
    <Animated.View style={[{ padding: 16 }, style]}>
      <PrimaryButton
        label={loading ? CTA_PENDING : CTA_LABEL}
        disabled={loading}
        onPress={onConfirm}
        testID="confirm_and_proceed_button"
      />
    </Animated.View>
  );
}

interface PlaceCardProps {
  place: { name: string; sub: string } | null;
  /** The map is moving, or the geocode is in flight: the place row is a skeleton. */
  loading: boolean;
  /** Latched on settle — the block must never flip mid-drag, that strobes. */
  showCta: boolean;
  /** Pauses the strip's copy rotation. */
  dragging: boolean;
  onConfirm(): void;
  reduced: boolean;
}

export function PlaceCard({
  place,
  loading,
  showCta,
  dragging,
  onConfirm,
  reduced,
}: PlaceCardProps) {
  return (
    <Animated.View
      layout={reduced ? undefined : LinearTransition.springify().damping(18).stiffness(220)}
    >
      <FloatingCard>
        {showCta ? <Strip /> : null}

        <View style={{ paddingTop: 16 }}>
          {loading || !place ? (
            <Animated.View
              key="skeleton"
              entering={FadeIn.duration(140)}
              exiting={FadeOut.duration(140)}
            >
              <PlaceSkeleton reduced={reduced} />
            </Animated.View>
          ) : (
            <Animated.View
              key="place"
              entering={reduced ? FadeIn.duration(120) : placeIn}
              exiting={FadeOut.duration(140)}
            >
              <View
                style={{
                  flexDirection: 'row',
                  alignItems: 'center',
                  gap: 4,
                  paddingHorizontal: 11,
                  paddingBottom: 4,
                }}
              >
                <MapPinSmall size={24} />
                <Text
                  className="font-figBold flex-1"
                  numberOfLines={1}
                  style={{
                    fontSize: tokens.type.subheading.size,
                    lineHeight: tokens.type.subheading.lh,
                    letterSpacing: tokens.type.subheading.ls,
                    color: tokens.color.inkMax,
                    includeFontPadding: false,
                  }}
                >
                  {place.name}
                </Text>
              </View>
              <Text
                className="font-fig"
                numberOfLines={2}
                style={{
                  paddingHorizontal: 16,
                  fontSize: tokens.type.body2.size,
                  lineHeight: tokens.type.body2.lh,
                  color: tokens.color.inkMuted,
                  includeFontPadding: false,
                }}
              >
                {place.sub}
              </Text>
            </Animated.View>
          )}
        </View>

        {showCta ? (
          <Animated.View
            key="cta"
            entering={reduced ? FadeIn.duration(120) : blockIn}
            exiting={FadeOut.duration(140)}
          >
            <ConfirmSlot loading={loading} onConfirm={onConfirm} reduced={reduced} />
          </Animated.View>
        ) : (
          <Animated.View
            key="warning"
            entering={reduced ? FadeIn.duration(120) : blockIn}
            exiting={FadeOut.duration(140)}
          >
            <WarningBox reduced={reduced} />
          </Animated.View>
        )}
      </FloatingCard>
    </Animated.View>
  );
}
