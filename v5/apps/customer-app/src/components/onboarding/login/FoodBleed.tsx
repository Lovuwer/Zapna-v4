import { type ReactNode, useEffect } from 'react';
import { View } from 'react-native';
import Animated, {
  useAnimatedStyle,
  useReducedMotion,
  useSharedValue,
  withDelay,
  withSpring,
  withTiming,
} from 'react-native-reanimated';
import Svg, { Circle, Defs, Ellipse, G, Path, RadialGradient, Rect, Stop } from 'react-native-svg';

/**
 * Six original vector groceries bleeding off the corners of the charcoal field (§5A.7).
 * Drawn, never lifted: the app's own `assets/products/*.webp` are white-background
 * packshots of real branded goods, so they would both paste white rectangles onto the
 * field and re-import third-party trade dress.
 *
 * Two items are clipped by the screen edge and three by the sheet — that clipping *is*
 * the composition, so nothing is shrunk to fit. Every body is: flat fill → upper-left
 * white radial → rim stroke in the hue darkened ~12%. The edge crops ground the forms
 * directly against the charcoal field.
 */

const LEMON = '#F5D33B';
const LEMON_DK = '#D9AE1E';
const TOMATO = '#E33A2E';
const TOMATO_DK = '#B3241C';
const PULP = '#C8A97E';
const PULP_DK = '#A98B62';
const EGG = '#F2EDE4';
const PEPPER = '#F08A21';
const PEPPER_DK = '#C4650E';
const APPLE = '#D92C3E';
const APPLE_DK = '#A11828';
const MILK = '#FBFBFD';
const MILK_DK = '#E6E9F2';
const MILK_CAP = '#1263D6';
const LEAF = '#2E7D32';
const STEM = '#3E7D32';
const TWIG = '#6B4A2B';

/** One light source, upper-left, on every item. */
function Gloss({ id }: { id: string }) {
  return (
    <RadialGradient id={id} cx="35%" cy="30%" r="70%">
      <Stop offset="0" stopColor="#FFFFFF" stopOpacity={0.45} />
      <Stop offset="1" stopColor="#FFFFFF" stopOpacity={0} />
    </RadialGradient>
  );
}

const ENTER_AT = 220; // ms — the food starts after the lockup, before the sheet (§5A.9)
const STAGGER = 45;

interface FoodItemProps {
  /** Stagger slot, and the sign of the settle rotation (alternating). */
  index: number;
  /** −1 for the bottom-left cluster, +1 for the bottom-right: each item enters from
   *  the edge it bleeds off, so the corners fill in rather than slide across. */
  dir: -1 | 1;
  left: number;
  top: number;
  /** Lands in a header band the caller has reserved for controls — see `hideAbove`. */
  hidden?: boolean;
  reduce: boolean;
  children: ReactNode;
}

function FoodItem({ index, dir, left, top, hidden, reduce, children }: FoodItemProps) {
  const settle = useSharedValue(0);
  const fade = useSharedValue(0);

  useEffect(() => {
    if (reduce) {
      settle.value = 1;
      fade.value = withTiming(1, { duration: 180 });
      return;
    }
    const delay = ENTER_AT + index * STAGGER;
    fade.value = withDelay(delay, withTiming(1, { duration: 220 }));
    settle.value = withDelay(delay, withSpring(1, { damping: 18, stiffness: 180 }));
  }, [index, reduce, settle, fade]);

  const style = useAnimatedStyle(() => {
    const away = reduce ? 0 : 1 - settle.value;
    return {
      opacity: fade.value,
      transform: [
        { translateX: dir * 19 * away }, // (±19, +23) = 30 dp along the outward diagonal
        { translateY: 23 * away },
        // Alternating sign — what stops six vector shapes reading as a sprite sheet.
        { rotate: `${(index % 2 === 0 ? 6 : -6) * away}deg` },
      ],
    };
  });

  if (hidden) return null;

  return (
    <Animated.View style={[{ position: 'absolute', left, top }, style]}>{children}</Animated.View>
  );
}

interface FoodBleedProps {
  /** Re-anchors the reference-canvas boxes on the real device (see login.tsx). */
  dx: number;
  dy: number;
  /**
   * Screen y below which an item may be drawn. Items landing above it are dropped rather
   * than clipped, so a caller whose top band holds controls (the expanded shell's Back arrow
   * and Skip pill) never gets artwork underneath them — F-007.
   */
  hideAbove?: number;
}

export function FoodBleed({ dx, dy, hideAbove = -Infinity }: FoodBleedProps) {
  const reduce = useReducedMotion();
  const at = (x: number, y: number) => ({
    left: x + dx,
    top: y + dy,
    hidden: y + dy < hideAbove,
    reduce,
  });

  return (
    <View pointerEvents="none" style={{ flex: 1 }}>
      {/* 1 — Lemon. x −15 → 35, y 401 → 454. Clipped by the left edge. */}
      <FoodItem index={0} dir={-1} {...at(-15, 401)}>
        <Svg width={50} height={53} viewBox="0 0 50 53">
          <Defs>
            <Gloss id="lemonGloss" />
          </Defs>
          <G transform="rotate(18 25 30)">
            <Path d="M5 26 L1 23 L2.5 32 Z" fill={LEMON_DK} />
            <Ellipse cx={25} cy={30} rx={23} ry={19} fill={LEMON} />
            <Ellipse cx={25} cy={30} rx={23} ry={19} fill="url(#lemonGloss)" />
            <Ellipse
              cx={25}
              cy={30}
              rx={22.2}
              ry={18.2}
              fill="none"
              stroke={LEMON_DK}
              strokeWidth={1.5}
            />
          </G>
        </Svg>
      </FoodItem>

      {/* 2 — Tomato. x 23 → 81, y 453 → 512. */}
      <FoodItem index={1} dir={-1} {...at(23, 453)}>
        <Svg width={58} height={59} viewBox="0 0 58 59">
          <Defs>
            <Gloss id="tomGloss" />
          </Defs>
          <Circle cx={29} cy={34} r={24} fill={TOMATO} />
          <Circle cx={29} cy={34} r={24} fill="url(#tomGloss)" />
          <Circle cx={29} cy={34} r={23.2} fill="none" stroke={TOMATO_DK} strokeWidth={1.5} />
          <G transform="rotate(15 29 12)">
            <Path
              d="M29 6 L30.5 9.9 L34.7 10.1 L31.5 12.8 L32.5 16.9 L29 14.6 L25.5 16.9 L26.5 12.8 L23.3 10.1 L27.5 9.9 Z"
              fill={LEAF}
            />
          </G>
        </Svg>
      </FoodItem>

      {/* 3 — Egg carton, 6 eggs on a 2 x 3 grid. x −27 → 69, y 519 → under the sheet.
          Clipped twice: by the left edge and by the sheet's top edge. */}
      <FoodItem index={2} dir={-1} {...at(-27, 519)}>
        <Svg width={96} height={110} viewBox="0 0 96 110">
          <Defs>
            <Gloss id="eggGloss" />
          </Defs>
          <G transform="rotate(-14 48 55)">
            <Rect x={6} y={26} width={84} height={58} rx={6} fill={PULP} />
            <Rect
              x={6.8}
              y={26.8}
              width={82.4}
              height={56.4}
              rx={5.2}
              fill="none"
              stroke={PULP_DK}
              strokeWidth={1.5}
            />
            {[41, 69].map((cy) =>
              [22.6, 48, 73.4].map((cx) => (
                <G key={`${cx}-${cy}`}>
                  <Ellipse cx={cx} cy={cy} rx={13} ry={14} fill={PULP_DK} />
                  <Ellipse cx={cx} cy={cy - 1} rx={11} ry={12.5} fill={EGG} />
                  <Ellipse cx={cx} cy={cy - 1} rx={11} ry={12.5} fill="url(#eggGloss)" />
                </G>
              ))
            )}
          </G>
        </Svg>
      </FoodItem>

      {/* 4 — Bell pepper: three overlapping lobes. x 77 → 129, y 564 → under the sheet. */}
      <FoodItem index={3} dir={-1} {...at(77, 564)}>
        <Svg width={52} height={66} viewBox="0 0 52 66">
          <Defs>
            <Gloss id="pepGloss" />
          </Defs>
          <Rect x={23.5} y={2} width={5} height={14} rx={2.5} fill={STEM} />
          <G>
            <Circle cx={16} cy={42} r={16} fill={PEPPER} />
            <Circle cx={36} cy={42} r={16} fill={PEPPER} />
            <Circle cx={26} cy={40} r={18} fill={PEPPER} />
            <Circle cx={26} cy={40} r={18} fill="url(#pepGloss)" />
            <Circle cx={16} cy={42} r={15.2} fill="none" stroke={PEPPER_DK} strokeWidth={1.5} />
            <Circle cx={36} cy={42} r={15.2} fill="none" stroke={PEPPER_DK} strokeWidth={1.5} />
          </G>
        </Svg>
      </FoodItem>

      {/* 5 — Apple. x 351 → 409, y 495 → 544. Clipped by the right edge. */}
      <FoodItem index={4} dir={1} {...at(351, 495)}>
        <Svg width={58} height={49} viewBox="0 0 58 49">
          <Defs>
            <Gloss id="appGloss" />
          </Defs>
          <G transform="rotate(20 28 6)">
            <Rect x={26.5} y={0} width={3} height={9} rx={1.5} fill={TWIG} />
          </G>
          <Circle cx={28} cy={27} r={21} fill={APPLE} />
          <Circle cx={28} cy={27} r={21} fill="url(#appGloss)" />
          <Circle cx={28} cy={27} r={20.2} fill="none" stroke={APPLE_DK} strokeWidth={1.5} />
          {/* 4-unit dimple where the stem meets the body */}
          <Ellipse cx={28} cy={7.5} rx={4} ry={2.4} fill={APPLE_DK} />
        </Svg>
      </FoodItem>

      {/* 6 — Milk bottle, laid diagonally into the corner. x 317 → 405, y 536 → under the
          sheet. Clipped twice: by the right edge and by the sheet. */}
      <FoodItem index={5} dir={1} {...at(317, 536)}>
        <Svg width={88} height={124} viewBox="0 0 102 144">
          <Defs>
            <Gloss id="milkGloss" />
          </Defs>
          <G transform="rotate(25 51 72)">
            <Rect x={37} y={8} width={28} height={15} rx={4} fill={MILK_CAP} />
            <Path d="M38 23 H64 L75.5 42 H26.5 Z" fill={MILK} />
            <Rect x={26.5} y={42} width={49} height={102} rx={20} fill={MILK} />
            <Rect x={26.5} y={42} width={49} height={102} rx={20} fill="url(#milkGloss)" />
            <Path
              d="M38 23 H64 L75.5 42 H26.5 Z"
              fill="none"
              stroke={MILK_DK}
              strokeWidth={1.5}
            />
            <Rect
              x={27.3}
              y={42.8}
              width={47.4}
              height={100.4}
              rx={19.2}
              fill="none"
              stroke={MILK_DK}
              strokeWidth={1.5}
            />
          </G>
        </Svg>
      </FoodItem>
    </View>
  );
}
