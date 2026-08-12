import { forwardRef, useEffect, useImperativeHandle } from 'react';
import { StyleSheet, View } from 'react-native';
import Animated, {
  cancelAnimation,
  Easing,
  useAnimatedStyle,
  useReducedMotion,
  useSharedValue,
  withDelay,
  withSequence,
  withTiming,
} from 'react-native-reanimated';
import Svg, { Circle, ClipPath, Defs, Ellipse, G, Path, Rect } from 'react-native-svg';
import { tokens } from '../../../theme/tokens';

/**
 * "Zip", the Zapna courier — original flat vector, drawn from scratch (blueprint §5D.4).
 * Y-pose, a kraft parcel in the left hand and a ringing bell in the right. The bell is
 * the semantic payload: it rings on entrance and again when the CTA asks for permission.
 *
 * The art is four registered layers rather than one tree, because the animated groups need
 * a transform origin that is *not* the box centre: an SVG `<G>` can't be driven by
 * Reanimated's style transforms, but an absolutely-filling `<Animated.View>` with
 * `transformOrigin` can — and every layer shares the same viewBox, so they stay in lockstep
 * at any rendered size. Bottom → top: body, waves, bell, hand.
 *
 * The hand is its own layer *above* the bell and does not move: it is welded to the arm's
 * cuff. The bell therefore swings about the point the hand grips it (GRIP), the way a real
 * handbell does. Ring the bell about its knob with the hand riding along and the hand
 * detaches from the wrist by ~11 units on every swing.
 */
export interface NotifyArtHandle {
  /** Swing the bell and bloom the waves out of it. Called on entrance and on CTA press. */
  ring(): void;
}

const C = {
  brand: tokens.color.primary, // the accent — jacket, arms, tape, waves
  onBrand: tokens.color.onPrimary, // readable mark on the amber jacket
  brandDk: '#A85800', // hem, cuffs, soles — one step below `color.brandDeep`
  brandLt: tokens.color.tileSelected, // the accent's palest tint — collar
  ink: tokens.color.ink, // #3E4152 — trousers
  inkDk: '#2A2D3A', // backpack, helmet, straps
  inkMax: tokens.color.inkMax, // #171A1F — brim, eyes, smile
  bell: tokens.color.star, // #FFC400
  bellDk: '#E0A800',
  skin: '#F0BE9B',
  skinDk: '#E3A97F',
  kraft: '#F0D3A8',
  kraftDk: '#E3C093',
  shoe: '#F2F5FF',
} as const;

/** Shared paint for the four ring arcs, and for the three sparks above the knob. */
const wave = {
  stroke: C.brand,
  strokeWidth: 6,
  strokeLinecap: 'round',
  fill: 'none',
} as const;
const spark = { ...wave, strokeWidth: 5, opacity: 0.5 } as const;

const BOX = { w: 288, h: 372 };
/** Where the hand holds the bell — and therefore the axis the bell swings about. */
const GRIP: [number, number] = [224, 90];
/** The bell mouth: the waves bloom out of it. */
const MOUTH: [number, number] = [224, 48];
const RING_LEG = 110; // ms per leg of the −9° +9° −5° +2° 0° swing
const BLOOM_MS = 240;
const RING_DELAY = 760; // after the art has sprung and settled
const OUTER_LAG = 90; // the outer wave pair trails the inner pair (§5D.5, 760 / 850)

/** A point in the viewBox as an RN `transformOrigin` — which must carry all 3 axes. */
const origin = (x: number, y: number): [string, string, number] => [
  `${(x / BOX.w) * 100}%`,
  `${(y / BOX.h) * 100}%`,
  0,
];

const swing = (deg: number) =>
  withTiming(deg, { duration: RING_LEG, easing: Easing.inOut(Easing.quad) });

export const NotifyArt = forwardRef<NotifyArtHandle, object>(function NotifyArt(_props, ref) {
  const reduce = useReducedMotion();
  const rot = useSharedValue(0);
  // Waves rest at 1 under reduced motion: they are part of the picture, not just motion.
  const bloomIn = useSharedValue(reduce ? 1 : 0);
  const bloomOut = useSharedValue(reduce ? 1 : 0);

  useImperativeHandle(ref, () => ({
    ring() {
      if (reduce) return;
      rot.value = withSequence(swing(-9), swing(9), swing(-5), swing(2), swing(0));
      // Re-bloom from nothing so a second ring reads as a fresh burst.
      bloomIn.value = withSequence(
        withTiming(0, { duration: 0 }),
        withTiming(1, { duration: BLOOM_MS })
      );
      bloomOut.value = withSequence(
        withTiming(0, { duration: 0 }),
        withDelay(OUTER_LAG, withTiming(1, { duration: BLOOM_MS }))
      );
    },
  }));

  useEffect(() => {
    if (reduce) return;
    rot.value = withDelay(
      RING_DELAY,
      withSequence(swing(-9), swing(9), swing(-5), swing(2), swing(0))
    );
    bloomIn.value = withDelay(RING_DELAY, withTiming(1, { duration: BLOOM_MS }));
    bloomOut.value = withDelay(
      RING_DELAY + OUTER_LAG,
      withTiming(1, { duration: BLOOM_MS })
    );
    return () => {
      cancelAnimation(rot);
      cancelAnimation(bloomIn);
      cancelAnimation(bloomOut);
    };
  }, [reduce, rot, bloomIn, bloomOut]);

  const bellStyle = useAnimatedStyle(() => ({
    transform: [{ rotate: `${rot.value}deg` }],
  }));
  const innerStyle = useAnimatedStyle(() => ({
    opacity: bloomIn.value,
    transform: [{ scale: 0.9 + bloomIn.value * 0.1 }],
  }));
  const outerStyle = useAnimatedStyle(() => ({
    opacity: bloomOut.value,
    transform: [{ scale: 0.9 + bloomOut.value * 0.1 }],
  }));

  return (
    <View
      accessible
      accessibilityRole="image"
      accessibilityLabel="A Zapna delivery partner holding a parcel and a ringing bell"
      style={styles.root}
      pointerEvents="none"
    >
      {/* Layer 1 — the courier and the parcel. Painted back to front. */}
      <Svg width="100%" height="100%" viewBox="0 0 288 372" preserveAspectRatio="xMidYMid meet">
        <Defs>
          <ClipPath id="helmetDome">
            <Path d="M106 92 a38 40 0 0 1 76 0 z" />
          </ClipPath>
        </Defs>

        {/* Ground shadow */}
        <Ellipse cx={144} cy={352} rx={88} ry={13} fill={C.ink} opacity={0.08} />

        {/* Backpack */}
        <Rect x={86} y={146} width={116} height={106} rx={28} fill={C.inkDk} />
        <Rect x={86} y={146} width={12} height={106} rx={6} fill="#FFF" opacity={0.06} />

        {/* Legs */}
        <Rect x={110} y={244} width={30} height={100} rx={15} fill={C.ink} />
        <Rect x={148} y={244} width={30} height={100} rx={15} fill={C.ink} />
        <Rect x={148} y={244} width={10} height={100} rx={5} fill="#000" opacity={0.08} />

        {/* Shoes, toes out */}
        <Rect x={87} y={330} width={56} height={28} rx={12} fill={C.shoe} />
        <Rect x={87} y={348} width={56} height={10} rx={5} fill={C.brandDk} />
        <Rect x={145} y={330} width={56} height={28} rx={12} fill={C.shoe} />
        <Rect x={145} y={348} width={56} height={10} rx={5} fill={C.brandDk} />

        {/* Arms — stroked, not filled, so they stay chunky and round */}
        <Path
          d="M112 172 C 88 168 66 152 58 128"
          stroke={C.brand}
          strokeWidth={26}
          strokeLinecap="round"
          fill="none"
        />
        <Path
          d="M176 172 C 202 166 220 140 224 112"
          stroke={C.brand}
          strokeWidth={26}
          strokeLinecap="round"
          fill="none"
        />
        <Circle cx={58} cy={128} r={13} fill={C.brandDk} />
        <Circle cx={224} cy={112} r={13} fill={C.brandDk} />
        <Circle cx={52} cy={112} r={14} fill={C.skin} />

        {/* Torso */}
        <Path
          d="M104 150 q0-16 16-18 h48 q16 2 16 18 l6 92 q1 14-13 14 h-66 q-14 0-13-14 z"
          fill={C.brand}
        />
        <Path d="M99 232 h90 l1 10 q1 14-13 14 h-66 q-14 0-13-14 z" fill={C.brandDk} />
        <Path
          d="M110 146 q-8 4-8 18 l4 84"
          stroke="#FFF"
          strokeWidth={6}
          strokeLinecap="round"
          opacity={0.12}
          fill="none"
        />
        <Rect x={142} y={150} width={4} height={82} rx={2} fill="#FFF" opacity={0.35} />

        {/* Straps */}
        <Rect x={112} y={140} width={12} height={66} rx={6} fill={C.inkDk} />
        <Rect x={164} y={140} width={12} height={66} rx={6} fill={C.inkDk} />
        <Rect x={110} y={182} width={16} height={8} rx={2} fill={C.brandDk} />
        <Rect x={162} y={182} width={16} height={8} rx={2} fill={C.brandDk} />

        {/* Chest mark — the Zapna lightning "Z", the same brand device as icons.tsx `Bolt`,
            redrawn in the art's coordinate space so it composes into this tree. */}
        <Path d="M120 168 h16 l-7 14 h10 l-22 26 8-22 h-9 z" fill={C.onBrand} />

        {/* Neck + V-collar */}
        <Rect x={132} y={118} width={24} height={26} rx={8} fill={C.skinDk} />
        <Path d="M126 136 l18 16 18-16 v10 l-18 16 -18-16 z" fill={C.brandLt} />

        {/* Parcel, in the left hand */}
        <G transform="rotate(-8 56 84)">
          <Rect x={14} y={52} width={82} height={64} rx={10} fill={C.kraft} />
          <Path d="M14 62 q0-10 10-10 h62 q10 0 10 10 v6 H14 z" fill={C.kraftDk} />
          <Rect x={46} y={52} width={16} height={64} fill={C.brand} opacity={0.92} />
          <Rect x={14} y={76} width={82} height={12} fill={C.brand} opacity={0.18} />
          <Rect x={66} y={92} width={22} height={16} rx={3} fill="#FFF" opacity={0.9} />
          <Rect x={69} y={96} width={16} height={1.5} fill={C.ink} opacity={0.45} />
          <Rect x={69} y={100} width={11} height={1.5} fill={C.ink} opacity={0.45} />
        </G>
        <Rect x={44} y={106} width={20} height={9} rx={4.5} fill={C.skin} />

        {/* Head — last, so the helmet sits over the collar */}
        <Ellipse cx={144} cy={94} rx={38} ry={40} fill={C.skin} />
        <Circle cx={107} cy={98} r={8} fill={C.skinDk} />
        <Circle cx={181} cy={98} r={8} fill={C.skinDk} />
        <Path d="M106 92 a38 40 0 0 1 76 0 z" fill={C.inkDk} />
        <G clipPath="url(#helmetDome)">
          <Rect x={137} y={52} width={14} height={40} fill={C.brand} />
        </G>
        <Rect x={98} y={86} width={92} height={12} rx={6} fill={C.inkMax} />
        <Rect x={100} y={92} width={16} height={26} rx={8} fill={C.inkDk} />
        <Rect x={172} y={92} width={16} height={26} rx={8} fill={C.inkDk} />
        <Path
          d="M112 112 q32 22 64 0"
          stroke={C.inkMax}
          strokeWidth={5}
          strokeLinecap="round"
          opacity={0.35}
          fill="none"
        />
        <Ellipse cx={130} cy={104} rx={4.5} ry={5.5} fill={C.inkMax} />
        <Ellipse cx={158} cy={104} rx={4.5} ry={5.5} fill={C.inkMax} />
        <Circle cx={131.5} cy={102} r={1.6} fill="#FFF" />
        <Circle cx={159.5} cy={102} r={1.6} fill="#FFF" />
        {/* Ours is pleased; the source mascot is startled. Deliberate. */}
        <Path
          d="M132 118 q12 10 24 0"
          stroke={C.inkMax}
          strokeWidth={4}
          strokeLinecap="round"
          fill="none"
        />
        <Ellipse cx={120} cy={114} rx={6} ry={4} fill="#E5786A" opacity={0.22} />
        <Ellipse cx={168} cy={114} rx={6} ry={4} fill="#E5786A" opacity={0.22} />
      </Svg>

      {/* Layer 2 — the ring waves, blooming out of the bell mouth. */}
      <Animated.View
        style={[styles.layer, { transformOrigin: origin(...MOUTH) }, outerStyle]}
      >
        <Svg width="100%" height="100%" viewBox="0 0 288 372" preserveAspectRatio="xMidYMid meet">
          <Path d="M170 20 a50 50 0 0 0 -8 44" {...wave} opacity={0.2} />
          {/* max x = 286: the outer arc stays inside the 288 box */}
          <Path d="M278 20 a50 50 0 0 1 8 44" {...wave} opacity={0.2} />
        </Svg>
      </Animated.View>
      <Animated.View
        style={[styles.layer, { transformOrigin: origin(...MOUTH) }, innerStyle]}
      >
        <Svg width="100%" height="100%" viewBox="0 0 288 372" preserveAspectRatio="xMidYMid meet">
          <Path d="M186 30 a34 34 0 0 0 -6 30" {...wave} opacity={0.38} />
          <Path d="M262 30 a34 34 0 0 1 6 30" {...wave} opacity={0.38} />
          <Path d="M224 2 v8" {...spark} />
          <Path d="M198 8 l4 7" {...spark} />
          <Path d="M250 8 l-4 7" {...spark} />
        </Svg>
      </Animated.View>

      {/* Layer 3 — the bell, swinging about the hand that holds it. */}
      <Animated.View style={[styles.layer, { transformOrigin: origin(...GRIP) }, bellStyle]}>
        <Svg width="100%" height="100%" viewBox="0 0 288 372" preserveAspectRatio="xMidYMid meet">
          <Path
            d="M224 18 c-20 0-33 15-33 33 v9 c0 8-4 11-9 15 h84 c-5-4-9-7-9-15 v-9 c0-18-13-33-33-33 z"
            fill={C.bell}
          />
          <Path
            d="M224 18 c20 0 33 15 33 33 v9 c0 8 4 11 9 15 h-42 z"
            fill={C.bellDk}
            opacity={0.55}
          />
          <Rect x={180} y={72} width={88} height={9} rx={4.5} fill={C.bellDk} />
          <Circle cx={224} cy={14} r={6} fill={C.bellDk} />
        </Svg>
      </Animated.View>

      {/* Layer 4 — the hand. Static: it belongs to the arm, so it holds the swing, not rides it. */}
      <Svg
        style={styles.layer}
        width="100%"
        height="100%"
        viewBox="0 0 288 372"
        preserveAspectRatio="xMidYMid meet"
      >
        <Circle cx={224} cy={92} r={15} fill={C.skin} />
        <Rect x={212} y={84} width={24} height={10} rx={5} fill={C.skin} />
      </Svg>
    </View>
  );
});

const styles = StyleSheet.create({
  root: { flex: 1, width: '100%' },
  layer: { ...StyleSheet.absoluteFillObject },
});
