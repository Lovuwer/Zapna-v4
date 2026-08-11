import { useEffect, useRef } from 'react';
import Animated, {
  Easing,
  cancelAnimation,
  useAnimatedStyle,
  useSharedValue,
  withRepeat,
  withSequence,
  withSpring,
  withTiming,
} from 'react-native-reanimated';
import Svg, {
  Circle,
  Defs,
  Ellipse,
  FeDropShadow,
  FeGaussianBlur,
  Filter,
  LinearGradient,
  Path,
  Stop,
} from 'react-native-svg';
import { tokens } from '../../../theme/tokens';

/**
 * The pin never moves — the map moves under it. Its tip is pinned to the exact screen
 * centre, and everything here is motion *about* that point: lift on grab, squash on
 * impact, and a slow accuracy-halo breathe while it rests.
 */

/** The marker's own ramp — our accent, lit. `color.primary` sits in the middle of it. */
const RAMP = ['#FFC073', '#FF8A00', '#B85E00'] as const;
const ANCHOR_DOT = '#C96B00';
const SHADOW = 'rgba(16,24,40,0.16)';

// The marker is authored in screen coordinates — a 48 x 67 window with the tip at
// (192, 416). It is a teardrop, not a disc: the source's ink measures 42 x 59, so the
// Ø42 head sits 21 dp above a 17 dp tail. (Draw it head-diameter-tall and the whole pin
// reads as a circle with a nub — the single tell that the marker was never measured.)
const BOX_W = 48;
const BOX_H = 67;
const VIEW_BOX = '168 355 48 67';
const TIP_X = 24; // 192 - 168
const TIP_Y = 61; // 416 - 355
const HEAD_Y = 378; // head centre; r 21 → ink spans y 357 → 416 (59), x 171 → 213 (42)
const MARKER = `M 192 416 C 183 400 171 394 171 ${HEAD_Y} A 21 21 0 1 1 213 ${HEAD_Y} C 213 394 201 400 192 416 Z`;

const HALO_R = 32; // settled radius; tightens to 22 once the camera is precise enough
const HALO_TIGHT = 22 / HALO_R;
const HALO_REST = 0.3;
const HALO_DIM = 0.14;

const SHADOW_W = 64;
const SHADOW_H = 32;
const SHADOW_REST = 0.16;
const SHADOW_DIM = 0.09;

const EASE_SIN = Easing.inOut(Easing.sin);

/** The 2 s idle breathe the source runs on its accuracy circle. */
const breatheScale = () =>
  withRepeat(
    withSequence(
      withTiming(1.06, { duration: 1000, easing: EASE_SIN }),
      withTiming(1, { duration: 1000, easing: EASE_SIN })
    ),
    -1
  );
const breatheOpacity = () =>
  withRepeat(
    withSequence(
      withTiming(0.22, { duration: 1000, easing: EASE_SIN }),
      withTiming(HALO_REST, { duration: 1000, easing: EASE_SIN })
    ),
    -1
  );

interface MapPinProps {
  /** True while a gesture — or the camera flight — owns the map. */
  dragging: boolean;
  /** True once the camera is zoomed in far enough to confirm: the halo tightens. */
  precise: boolean;
  reduced: boolean;
}

export function MapPin({ dragging, precise, reduced }: MapPinProps) {
  const lift = useSharedValue(0);
  const squash = useSharedValue(0);
  const haloScale = useSharedValue(1);
  const haloOpacity = useSharedValue(HALO_REST);
  const haloTight = useSharedValue(1);
  const shadowScale = useSharedValue(1);
  const shadowOpacity = useSharedValue(SHADOW_REST);

  const mounted = useRef(false);

  useEffect(
    () => () => {
      cancelAnimation(haloScale);
      cancelAnimation(haloOpacity);
    },
    [haloScale, haloOpacity]
  );

  useEffect(() => {
    if (reduced) return;
    // First pass is the mount, not a drop — the pin has nothing to land from yet.
    if (!mounted.current) {
      mounted.current = true;
      haloScale.value = breatheScale();
      haloOpacity.value = breatheOpacity();
      return;
    }

    if (dragging) {
      lift.value = withTiming(1, { duration: 140, easing: Easing.out(Easing.quad) });
      shadowScale.value = withTiming(0.72, { duration: 140, easing: Easing.out(Easing.quad) });
      shadowOpacity.value = withTiming(SHADOW_DIM, { duration: 120 });
      cancelAnimation(haloScale);
      cancelAnimation(haloOpacity);
      haloScale.value = withTiming(0.92, { duration: 120 });
      haloOpacity.value = withTiming(HALO_DIM, { duration: 120 });
      return;
    }

    lift.value = withSpring(0, { mass: 0.7, damping: 14, stiffness: 260 });
    // Squash reads as impact only because the origin is the tip — the point never
    // leaves the map, the body compresses onto it.
    squash.value = withSequence(
      withTiming(1, { duration: 90, easing: Easing.out(Easing.quad) }),
      withSpring(0, { damping: 12, stiffness: 300 })
    );
    shadowScale.value = withSequence(
      withTiming(1.15, { duration: 180, easing: Easing.out(Easing.quad) }),
      withSpring(1, { damping: 12, stiffness: 300 })
    );
    shadowOpacity.value = withTiming(SHADOW_REST, { duration: 180 });
    haloScale.value = withSequence(
      withTiming(1.18, { duration: 210, easing: Easing.out(Easing.cubic) }),
      withTiming(1, { duration: 210, easing: EASE_SIN }),
      breatheScale()
    );
    haloOpacity.value = withSequence(
      withTiming(HALO_REST, { duration: 420 }),
      breatheOpacity()
    );
  }, [dragging, reduced, lift, squash, haloScale, haloOpacity, shadowScale, shadowOpacity]);

  useEffect(() => {
    if (reduced) {
      haloTight.value = precise ? HALO_TIGHT : 1;
      return;
    }
    // The tighten overshoots and springs back — that overshoot *is* the "pulse once"
    // the CTA's arrival gets, and it leaves the breathe loop on haloScale untouched.
    haloTight.value = precise
      ? withSequence(
          withTiming(HALO_TIGHT * 0.9, { duration: 160, easing: Easing.out(Easing.cubic) }),
          withSpring(HALO_TIGHT, { damping: 14, stiffness: 260 })
        )
      : withTiming(1, { duration: 260, easing: Easing.out(Easing.cubic) });
  }, [precise, reduced, haloTight]);

  const haloStyle = useAnimatedStyle(() => ({
    opacity: haloOpacity.value,
    transform: [{ scale: haloScale.value * haloTight.value }],
  }));

  const shadowStyle = useAnimatedStyle(() => ({
    opacity: shadowOpacity.value,
    transform: [{ scale: shadowScale.value }],
  }));

  const markerStyle = useAnimatedStyle(() => ({
    transform: [
      { translateY: -10 * lift.value },
      { scaleX: (1 - 0.04 * lift.value) * (1 + 0.12 * squash.value) },
      { scaleY: (1 + 0.06 * lift.value) * (1 - 0.12 * squash.value) },
    ],
  }));

  return (
    <>
      <Animated.View
        style={[
          {
            position: 'absolute',
            left: '50%',
            top: '50%',
            marginLeft: -HALO_R,
            marginTop: -HALO_R,
            width: HALO_R * 2,
            height: HALO_R * 2,
            borderRadius: HALO_R,
            backgroundColor: tokens.color.primary,
          },
          haloStyle,
        ]}
      />

      <Animated.View
        style={[
          {
            position: 'absolute',
            left: '50%',
            top: '50%',
            marginLeft: -SHADOW_W / 2,
            marginTop: 3 - SHADOW_H / 2, // the ellipse sits 3 dp below the tip
          },
          shadowStyle,
        ]}
      >
        <Svg width={SHADOW_W} height={SHADOW_H}>
          <Defs>
            <Filter id="pinBlur" x="-30%" y="-80%" width="160%" height="260%">
              <FeGaussianBlur stdDeviation={3} />
            </Filter>
          </Defs>
          <Ellipse
            cx={SHADOW_W / 2}
            cy={SHADOW_H / 2}
            rx={19}
            ry={6}
            fill={SHADOW}
            filter="url(#pinBlur)"
          />
        </Svg>
      </Animated.View>

      <Animated.View
        style={[
          {
            position: 'absolute',
            left: '50%',
            top: '50%',
            marginLeft: -TIP_X,
            marginTop: -TIP_Y,
            transformOrigin: [TIP_X, TIP_Y, 0],
          },
          markerStyle,
        ]}
      >
        <Svg width={BOX_W} height={BOX_H} viewBox={VIEW_BOX}>
          <Defs>
            <LinearGradient id="pinRamp" x1="0" y1="0" x2="1" y2="1">
              <Stop offset="0" stopColor={RAMP[0]} />
              <Stop offset="0.38" stopColor={RAMP[1]} />
              <Stop offset="1" stopColor={RAMP[2]} />
            </LinearGradient>
            <Filter id="pinDrop" x="-30%" y="-30%" width="160%" height="160%">
              <FeDropShadow
                dx={0}
                dy={3}
                stdDeviation={4}
                floodColor="#101828"
                floodOpacity={0.2}
              />
            </Filter>
          </Defs>
          <Path d={MARKER} fill="url(#pinRamp)" filter="url(#pinDrop)" />
          <Circle cx={192} cy={HEAD_Y - 2} r={8.5} fill={tokens.color.surface} />
          <Circle cx={192} cy={416} r={3} fill={ANCHOR_DOT} />
        </Svg>
      </Animated.View>
    </>
  );
}
