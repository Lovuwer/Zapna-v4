import { useEffect } from 'react';
import { Text, View } from 'react-native';
import Animated, {
  Easing,
  cancelAnimation,
  useAnimatedStyle,
  useSharedValue,
  withRepeat,
  withSequence,
  withTiming,
} from 'react-native-reanimated';
import Svg, { Circle, Path } from 'react-native-svg';
import { tokens } from '../../../theme/tokens';

/**
 * The pink "you're too far out to place a pin" box. Its caret points up out of the
 * top-left corner; the caret is a separate shape that overlaps the box by 1 dp, which is
 * what keeps the two identical fills from showing an antialiasing seam between them.
 */

const COPY = 'Zoom in to place the pin at exact delivery location';

const CARET_W = 8;
const CARET_H = 12;
/** Apex, measured from the box's start edge. */
const CARET_X = 12;
/** 50 dp glyph slot + 8 dp top and bottom. */
const BOX_H = 66;
const SLOT = 50;

/** The source ships a Lottie here; this is an original glyph with the same nudge. */
function ZoomGlyph({ reduced }: { reduced: boolean }) {
  const pulse = useSharedValue(1);

  useEffect(() => {
    // The only unbounded animation on this screen that ignored the OS setting — its two
    // siblings (MapPin's halo breathe, PlaceCard's skeleton sweep) were already gated by
    // the `reduced` prop threaded down from the map. This one was not.
    if (reduced) return;
    pulse.value = withRepeat(
      withSequence(
        withTiming(0.9, { duration: 600, easing: Easing.inOut(Easing.sin) }),
        withTiming(1, { duration: 600, easing: Easing.inOut(Easing.sin) })
      ),
      -1
    );
    return () => cancelAnimation(pulse);
  }, [pulse, reduced]);

  const style = useAnimatedStyle(() => ({ transform: [{ scale: pulse.value }] }));

  return (
    <Animated.View style={style}>
      <Svg width={SLOT} height={SLOT} viewBox="0 0 50 50" opacity={0.6}>
        <Circle
          cx={25}
          cy={20}
          r={7.5}
          stroke={tokens.color.alert}
          strokeWidth={2}
          fill="none"
        />
        <Path
          d="M30.3 25.3 36 31M3 13 9 22 3 31M47 13 41 22 47 31"
          stroke={tokens.color.alert}
          strokeWidth={2}
          strokeLinecap="round"
          strokeLinejoin="round"
          fill="none"
        />
      </Svg>
    </Animated.View>
  );
}

export function WarningBox({ reduced }: { reduced: boolean }) {
  return (
    <View
      accessibilityRole="alert"
      accessibilityLabel={COPY}
      style={{ marginTop: 4, marginHorizontal: 8, marginBottom: 8 }}
    >
      <View
        style={{
          marginTop: CARET_H,
          height: BOX_H,
          borderRadius: tokens.radius.btn,
          backgroundColor: tokens.color.alertSub,
          flexDirection: 'row',
          alignItems: 'center',
        }}
      >
        <Text
          className="font-figMed flex-1"
          numberOfLines={2}
          style={{
            paddingLeft: 12,
            paddingRight: 16,
            fontSize: tokens.type.body2.size,
            lineHeight: tokens.type.body2.lh,
            color: tokens.color.alert,
            includeFontPadding: false,
          }}
        >
          {COPY}
        </Text>
        <View style={{ marginRight: 12 }}>
          <ZoomGlyph reduced={reduced} />
        </View>
      </View>

      {/* Drawn last and 1 dp into the box, so the join disappears. */}
      <View
        style={{
          position: 'absolute',
          left: CARET_X - CARET_W / 2,
          top: 0,
        }}
      >
        <Svg width={CARET_W} height={CARET_H + 1} viewBox={`0 0 ${CARET_W} ${CARET_H + 1}`}>
          <Path
            d={`M0 ${CARET_H + 1} L${CARET_W / 2} 0 L${CARET_W} ${CARET_H + 1} Z`}
            fill={tokens.color.alertSub}
          />
        </Svg>
      </View>
    </View>
  );
}
