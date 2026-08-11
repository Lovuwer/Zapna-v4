import { type ReactNode } from 'react';
import { Pressable, View, type StyleProp, type ViewStyle, useWindowDimensions } from 'react-native';
import { StatusBar } from 'expo-status-bar';
import Animated, { type AnimatedStyle } from 'react-native-reanimated';
import { useSafeAreaInsets } from 'react-native-safe-area-context';
import { BackArrow } from '../icons';
import { tokens } from '../../../theme/tokens';
import { FoodBleed } from './FoodBleed';
import { SkipPill } from './SkipPill';
import { ZapnaMark } from './ZapnaMark';
import { ZapnaWordmark } from './ZapnaWordmark';

const REF_WIDTH = 384;
const COMPACT_SHEET_TOP = 615;
const COMPACT_LOCKUP_TOP = 237;

/** Measured off the reference: the auth sheet's top edge sits at 145 dp on a 384 × 832 dp screen. */
const EXPANDED_SHEET_TOP = 145;
/** The grocery world's own origin, so the tomato lands just above the taller sheet's edge. */
const EXPANDED_FOOD_TOP = 515;
/** The lockup is the same one component, shrunk to 0.58 to clear the taller sheet. */
const EXPANDED_LOCKUP_TOP = 52;
const EXPANDED_LOCKUP_SCALE = 0.58;

/**
 * F-007. Only 145 dp of charcoal survives on the expanded variant, and the Back arrow and
 * Skip pill both live in its top band. The lemon (reference y 401) landed at y 31 there: a
 * third of it off the left edge of the *screen* rather than clipped by the sheet, with the
 * white Back arrow drawn straight over its pale yellow — the screen's only escape hatch at
 * the lowest-contrast point on it. Nothing whose reference top lands above this line is drawn
 * on the expanded variant, so the band belongs to the controls; the tomato (y 83) and apple
 * (y 125) still rise out of the sheet's edge exactly as the composition intends. The compact
 * variant passes no value and is untouched.
 */
const HEADER_BAND = 64;

export type LoginShellVariant = 'compact' | 'expanded';

interface LoginShellProps {
  children: ReactNode;
  /** The compact sheet's full height, including the safe-area bottom inset. Expanded
   *  sheets ignore it: they are anchored to `EXPANDED_SHEET_TOP` and stretch to the
   *  bottom, so a keyboard-resized window can never push their heading off screen. */
  sheetHeight?: number;
  variant?: LoginShellVariant;
  showBack?: boolean;
  onBack?: () => void;
  showSkip?: boolean;
  onSkip?: () => void;
  style?: StyleProp<ViewStyle>;
  sheetStyle?: StyleProp<AnimatedStyle<ViewStyle>>;
  contentStyle?: StyleProp<AnimatedStyle<ViewStyle>>;
  foodStyle?: StyleProp<AnimatedStyle<ViewStyle>>;
  headerStyle?: StyleProp<AnimatedStyle<ViewStyle>>;
  markStyle?: StyleProp<AnimatedStyle<ViewStyle>>;
  wordmarkStyle?: StyleProp<AnimatedStyle<ViewStyle>>;
  skipStyle?: StyleProp<AnimatedStyle<ViewStyle>>;
}

/**
 * The shared authentication composition: an opaque sheet masks one stable charcoal world
 * of groceries and the Zapna lockup. The expanded variant changes only the reference anchor
 * for that world, so phone and OTP never grow their own near-identical headers.
 */
export function LoginShell({
  children,
  sheetHeight = 0,
  variant = 'compact',
  showBack = false,
  onBack,
  showSkip = false,
  onSkip,
  style,
  sheetStyle,
  contentStyle,
  foodStyle,
  headerStyle,
  markStyle,
  wordmarkStyle,
  skipStyle,
}: LoginShellProps) {
  const insets = useSafeAreaInsets();
  const { width, height } = useWindowDimensions();
  const expanded = variant === 'expanded';
  const sheetTop = expanded ? EXPANDED_SHEET_TOP : Math.max(0, height - sheetHeight);
  const dx = (width - REF_WIDTH) / 2;
  const foodDy = expanded
    ? sheetTop - EXPANDED_FOOD_TOP
    : sheetTop - COMPACT_SHEET_TOP;
  const lockupTop = expanded
    ? EXPANDED_LOCKUP_TOP
    : COMPACT_LOCKUP_TOP + (sheetTop - COMPACT_SHEET_TOP);

  return (
    <View style={[{ flex: 1, backgroundColor: tokens.color.chrome }, style]}>
      <StatusBar style="light" />

      {/* F-004, and the finding's premise is wrong — measured on device, both ways. The ~90
          `b`/`h`/`j` nodes the report counts are real, but they live only in a tree captured
          with `FLAG_INCLUDE_NOT_IMPORTANT_VIEWS`, which `uiautomator dump` and `agent-device
          snapshot` both set and a screen reader does not. `uiautomator dump --compressed` —
          the importance-filtered tree TalkBack actually walks — is 14 nodes on this screen
          with these props and 14 nodes with them deleted: an `RNSVGPath` is
          `IMPORTANT_FOR_ACCESSIBILITY_AUTO` with no label, action or listener, so it was
          never a stop. Nobody was swiping past 90 nodes to reach a button.
          The props stay anyway, because they are the one-line guarantee that it stays that
          way if `react-native-svg` ever marks its renderables focusable, and because marking
          decorative art as decorative is what the markup should say. They are not a repair,
          and the slow snapshots the report also blames on this are untouched by them. */}
      <Animated.View
        pointerEvents="none"
        accessibilityElementsHidden
        importantForAccessibility="no-hide-descendants"
        style={[{ position: 'absolute', inset: 0 }, foodStyle]}
      >
        <FoodBleed dx={dx} dy={foodDy} hideAbove={expanded ? HEADER_BAND : undefined} />
      </Animated.View>

      <Animated.View
        pointerEvents="none"
        accessibilityElementsHidden
        importantForAccessibility="no-hide-descendants"
        style={[
          { position: 'absolute', top: lockupTop, left: 0, right: 0, alignItems: 'center' },
          headerStyle,
        ]}
      >
        <View
          style={
            expanded
              ? {
                  // Top-centre origin: a default centre-scale would drop the wordmark's
                  // baseline behind the sheet.
                  transform: [{ scale: EXPANDED_LOCKUP_SCALE }],
                  transformOrigin: 'top center',
                }
              : undefined
          }
        >
          <Animated.View style={markStyle}>
            <ZapnaMark />
          </Animated.View>
          <Animated.View style={[{ marginTop: 26 }, wordmarkStyle]}>
            <ZapnaWordmark />
          </Animated.View>
        </View>
      </Animated.View>

      {showBack && onBack ? (
        <Pressable
          accessibilityRole="button"
          accessibilityLabel="Back"
          hitSlop={12}
          onPress={onBack}
          style={{ position: 'absolute', top: insets.top + 14, left: 16, padding: 4 }}
        >
          <BackArrow size={30} color={tokens.color.surface} />
        </Pressable>
      ) : null}

      {showSkip && onSkip ? (
        <Animated.View style={[{ position: 'absolute', top: insets.top, right: 16 }, skipStyle]}>
          <SkipPill onPress={onSkip} />
        </Animated.View>
      ) : null}

      <Animated.View
        style={[
          {
            position: 'absolute',
            left: 0,
            right: 0,
            bottom: 0,
            ...(expanded ? { top: EXPANDED_SHEET_TOP } : { height: sheetHeight }),
            overflow: 'hidden',
            backgroundColor: tokens.color.surface,
            borderTopLeftRadius: tokens.radius.card,
            borderTopRightRadius: tokens.radius.card,
          },
          sheetStyle,
        ]}
      >
        <Animated.View style={[{ flex: 1 }, contentStyle]}>{children}</Animated.View>
      </Animated.View>
    </View>
  );
}
