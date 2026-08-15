import { useEffect, useState, type ReactNode } from 'react';
import { Pressable, type StyleProp, Text, View, type ViewStyle } from 'react-native';
import { Ionicons } from '@expo/vector-icons';
import Animated, {
  cancelAnimation,
  Easing,
  FadeIn,
  FadeOut,
  LinearTransition,
  useAnimatedStyle,
  useSharedValue,
  withTiming,
} from 'react-native-reanimated';
import type { Product, Variant } from '../../api/types';
import { useCart } from '../../store/cart';
import { hapticTick } from '../../lib/haptics';
import { tokens } from '../../theme/tokens';

type Size = 'card' | 'row' | 'wide';

interface AddStepperProps {
  product: Product;
  variant: Variant;
  size?: Size;
  /** Fires on every add (initial ADD/`+` and each subsequent `+`). Optional. */
  onAdd?: () => void;
}

// Card morph: square "+" ⇄ "− N +" pill grows over ~200 ms ease-out; the shell
// clips its interior so the content blanks/crossfades while the width settles.
const MORPH = LinearTransition.duration(200).easing(Easing.out(Easing.ease));
const CONTENT_IN = FadeIn.duration(140).delay(70);
const CONTENT_OUT = FadeOut.duration(90);

const AnimatedPressable = Animated.createAnimatedComponent(Pressable);
// Every control here is an icon-sized target on a light fill. The local 18% chrome wash this
// used to carry never rendered — it was a background ripple, which RN 0.81 discards; see
// `tokens.ripple`.
const RIPPLE = tokens.ripple.iconOnLight;

/** The card pill's fixed height — dense by design, so the 44 dp floor is bought with slop. */
export const CARD_STEPPER_HEIGHT = 33;
/**
 * A touch is resolved by walking DOWN the tree, testing each box plus its own hitSlop, so slop
 * on the innermost pressable alone never escapes the pill: the shell here — and the card's
 * absolute wrapper — carry the same value (F-062/F-124).
 */
export const CARD_STEPPER_SLOP = (tokens.size.control - CARD_STEPPER_HEIGHT) / 2;
/** `h-8` on the sheet's row variant. */
const ROW_STEPPER_HEIGHT = 32;

/**
 * qty===0 → add control; qty>0 → [− qty +] stepper on the same footprint.
 * `card` (PLP/rail) is an icon-only "+" square (33 dp, 1.5 px primary border) that
 * morphs into a ~96 dp pill; `wide` (PDP) and `row` (sheet) keep the labeled ADD
 * wordmark. Public contract is {product, variant, size, onAdd}. The digit swap is
 * instant; only the width morphs (card) and every tap has press feedback.
 */
export function AddStepper({ product, variant, size = 'card', onAdd }: AddStepperProps) {
  // Narrow selector returning a primitive: re-renders only when THIS line's qty changes.
  const qty = useCart(
    (s) => s.lines.find((l) => l.productId === product.id && l.variantId === variant.id)?.qty ?? 0
  );
  const add = useCart((s) => s.add);
  const decrement = useCart((s) => s.decrement);

  // Gate enter/exit so the +⇄stepper fade plays only on a real qty change — NOT every
  // time a recycled card scrolls back into view (FlatList remounts it). State (not a ref)
  // so the post-mount re-render re-commits the current branch WITH `exiting` set, keeping
  // the first toggle's exit fade symmetric while the on-mount enter stays suppressed.
  const [armed, setArmed] = useState(false);
  useEffect(() => {
    setArmed(true);
  }, []);

  const handleAdd = () => {
    hapticTick();
    add(product, variant);
    onAdd?.();
  };

  const handleDecrement = () => {
    hapticTick();
    decrement(product.id, variant.id);
  };

  // Card variant: icon-only "+" square morphing into a pill.
  if (size === 'card') {
    return (
      <Animated.View
        layout={MORPH}
        hitSlop={CARD_STEPPER_SLOP}
        style={{
          alignSelf: 'flex-start',
          height: CARD_STEPPER_HEIGHT,
          borderRadius: tokens.radius.btn,
          borderWidth: 1.5,
          borderColor: tokens.color.accentInk,
          backgroundColor: tokens.color.surface,
          overflow: 'hidden',
        }}
      >
        {qty === 0 ? (
          <Animated.View
            key="add"
            entering={armed ? CONTENT_IN : undefined}
            exiting={armed ? CONTENT_OUT : undefined}
          >
            <BouncePressable
              accessibilityLabel={`Add ${product.name}`}
              hitSlop={CARD_STEPPER_SLOP}
              onPress={handleAdd}
              testID={`golden-add-product-${product.id}`}
              style={{
                width: CARD_STEPPER_HEIGHT,
                height: CARD_STEPPER_HEIGHT,
                alignItems: 'center',
                justifyContent: 'center',
              }}
            >
              <Ionicons name="add" size={18} color={tokens.color.accentInk} />
            </BouncePressable>
          </Animated.View>
        ) : (
          <Animated.View
            key="step"
            entering={armed ? CONTENT_IN : undefined}
            exiting={armed ? CONTENT_OUT : undefined}
            style={{
              height: CARD_STEPPER_HEIGHT,
              minWidth: 96,
              flexDirection: 'row',
              alignItems: 'center',
              justifyContent: 'space-between',
              paddingHorizontal: 10,
            }}
          >
            <BouncePressable
              accessibilityLabel="Decrease quantity"
              hitSlop={tokens.hitSlop.compactText}
              onPress={handleDecrement}
              style={{ paddingHorizontal: 2 }}
            >
              <Text className="font-figBold text-accentInk text-lg">−</Text>
            </BouncePressable>
            {/* F-063 — read as a naked "1" between two badge names. It is a quantity; say so. */}
            <Text accessibilityLabel={`${qty} in cart`} className="font-figBold text-accentInk text-sm">
              {qty}
            </Text>
            <BouncePressable
              accessibilityLabel="Increase quantity"
              hitSlop={tokens.hitSlop.compactText}
              onPress={handleAdd}
              testID={`golden-increase-product-${product.id}`}
              style={{ paddingHorizontal: 2 }}
            >
              <Text className="font-figBold text-accentInk text-lg">+</Text>
            </BouncePressable>
          </Animated.View>
        )}
      </Animated.View>
    );
  }

  // Wide (PDP) / row (sheet): labeled ADD button + matching stepper.
  const wide = size === 'wide';
  // `wide` is a 48 dp shell already; `row` is 32 (h-8) and buys the 44 dp floor with slop.
  const shellSlop = wide ? undefined : (tokens.size.control - ROW_STEPPER_HEIGHT) / 2;
  const height = wide ? 'h-12' : 'h-8';
  const label = wide ? 'text-base' : 'text-xs';
  const glyph = wide ? 'text-xl' : 'text-lg';
  const shell = `${height} rounded-btn ${wide ? 'bg-primary' : 'border border-accentInk bg-surface'}`;
  // Two different accents because they are two different jobs. `wide` FILLS with the accent, so
  // its label is the on-accent ink; the outlined variant puts the accent ON white, where the
  // fill colour is 2.36:1 and only `accentInk` reads.
  const fg = wide ? 'text-onPrimary' : 'text-accentInk';

  return (
    <Animated.View
      layout={LinearTransition.duration(200).easing(Easing.out(Easing.ease))}
      style={{ alignSelf: wide ? 'stretch' : 'flex-start' }}
    >
      {qty === 0 ? (
        <Pressable
          accessibilityRole="button"
          accessibilityLabel={`Add ${product.name}`}
          hitSlop={shellSlop}
          onPress={handleAdd}
          android_ripple={RIPPLE}
          style={pressedOpacity}
          className={`${shell} ${wide ? 'w-full' : ''} items-center justify-center px-6`}
        >
          <Text className={`font-figBold ${fg} ${label}`}>ADD</Text>
        </Pressable>
      ) : (
        <View
          hitSlop={shellSlop}
          className={`${shell} ${wide ? 'w-full px-6' : 'px-3'} flex-row items-center justify-between`}
        >
          <Pressable
            accessibilityRole="button"
            accessibilityLabel="Decrease quantity"
            hitSlop={tokens.hitSlop.compactText}
            android_ripple={RIPPLE}
            style={pressedOpacity}
            onPress={handleDecrement}
          >
            <Text className={`font-figBold ${fg} ${glyph}`}>−</Text>
          </Pressable>
          <Text
            accessibilityLabel={`${qty} in cart`}
            className={`font-figBold ${fg} ${label} ${wide ? 'px-6' : 'px-3'}`}
          >
            {qty}
          </Text>
          <Pressable
            accessibilityRole="button"
            accessibilityLabel="Increase quantity"
            hitSlop={tokens.hitSlop.compactText}
            android_ripple={RIPPLE}
            style={pressedOpacity}
            onPress={handleAdd}
          >
            <Text className={`font-figBold ${fg} ${glyph}`}>+</Text>
          </Pressable>
        </View>
      )}
    </Animated.View>
  );
}

const pressedOpacity = ({ pressed }: { pressed: boolean }): StyleProp<ViewStyle> => ({
  opacity: pressed ? 0.6 : 1,
});

/** Pressable with a pressed-scale bounce + dark ripple (the card variant's feedback). */
function BouncePressable({
  onPress,
  children,
  style,
  accessibilityLabel,
  hitSlop,
  testID,
}: {
  onPress(): void;
  children: ReactNode;
  style?: StyleProp<ViewStyle>;
  accessibilityLabel: string;
  hitSlop?: number;
  testID?: string;
}) {
  const scale = useSharedValue(1);
  const animatedStyle = useAnimatedStyle(() => ({ transform: [{ scale: scale.value }] }));

  // Cards unmount as they scroll off the PLP grid / rails; stop any in-flight bounce so
  // Reanimated isn't left driving a shared value on a gone view (matches ProductCard /
  // CartPillView cleanup hygiene).
  useEffect(() => () => cancelAnimation(scale), [scale]);

  return (
    <AnimatedPressable
      accessibilityRole="button"
      accessibilityLabel={accessibilityLabel}
      testID={testID}
      hitSlop={hitSlop}
      android_ripple={RIPPLE}
      onPressIn={() => {
        scale.value = withTiming(0.86, { duration: 80 });
      }}
      onPressOut={() => {
        scale.value = withTiming(1, { duration: 120 });
      }}
      onPress={onPress}
      style={[style, animatedStyle]}
    >
      {children}
    </AnimatedPressable>
  );
}
