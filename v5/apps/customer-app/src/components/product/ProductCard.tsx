import { Dimensions, Pressable, Text, View } from 'react-native';
import Animated from 'react-native-reanimated';
import type { Product } from '../../api/types';
import { isBestseller, isChilled, productCardAccessibilityLabel } from '../../lib/productBadges';
import { ProductArtwork } from './ProductArtwork';
import { AddStepper, CARD_STEPPER_HEIGHT, CARD_STEPPER_SLOP } from '../ui/AddStepper';
import { CornerBadge } from './CornerBadge';
import { PriceBlock } from '../ui/PriceBlock';
import { FoodTypeMark } from '../ui/FoodTypeMark';
import { RatingRow } from '../ui/RatingRow';
import { hapticTap } from '../../lib/haptics';
import { usePressFeedback } from '../../lib/motion';
import { tokens, withAlpha } from '../../theme/tokens';

const AnimatedPressable = Animated.createAnimatedComponent(Pressable);

// Reference sold-out stamp red, verbatim from the APK vector (deliberately not `alert`).
// Flat stand-in for the reference's red-subtle gradient + white veil over the image —
// a light wash, not a pink tint.
const SOLD_OUT_VEIL = withAlpha(tokens.color.alertSub, 0.35);

interface ProductCardProps {
  product: Product;
  /** Fixed card width (rails pass ~40% screen; PLP grid passes column width). */
  width?: number;
  /** Opens the PDP (Task 11 wires this on the PLP). No-op elsewhere. */
  onPress?: (product: Product) => void;
}

const DEFAULT_WIDTH = Dimensions.get('window').width * 0.42;

/** How far the stepper hangs below the image (its centre lands ~4 dp past the edge). */
const STEPPER_OVERHANG = 20;
/**
 * The expanded stepper is `minWidth: 96` and grows leftward, so on a 115 dp rail card it runs
 * clean over the bottom-left corner. Nothing can sit under it — it is opaque — so the FSSAI mark
 * clears it *vertically* instead, which holds at every card width the feed renders (F-123).
 */
const MARK_BOTTOM = CARD_STEPPER_HEIGHT - STEPPER_OVERHANG;

/**
 * The single product card template — reused by Home rails and the PLP grid.
 * Image sits in a grouped-bg rounded container with the AddStepper overlapping its
 * bottom edge; details stack below.
 */
export function ProductCard({ product, width = DEFAULT_WIDTH, onPress }: ProductCardProps) {
  const variant = product.variants[0];

  const imageHeight = width; // square image container
  const soldOut = !!product.soldOut;
  const bestseller = isBestseller(product);
  const chilled = isChilled(product);

  // The most-tapped control in the app, and until now it acknowledged nothing. The reference
  // tile's press animator is 50 ms (`tokens.motion.productPress`, plp.md §F.5) but its target
  // was never captured, so this is the shared verified press treatment at the measured
  // duration — no scale, no elevation. A card with no destination stays inert rather than
  // promising a tap it will not honour.
  const press = usePressFeedback(tokens.motion.productPress);

  return (
    <AnimatedPressable
      // F-063 — one sentence instead of the fragment list Android assembled from the children.
      // The stepper's own controls sit outside this label and stay separately reachable.
      accessibilityLabel={productCardAccessibilityLabel(product, variant)}
      style={[{ width }, press.style]}
      onPressIn={onPress ? press.onPressIn : undefined}
      onPressOut={onPress ? press.onPressOut : undefined}
      onPress={
        onPress
          ? () => {
              hapticTap();
              onPress(product);
            }
          : undefined
      }
    >
      {/* The stepper is absolutely placed here but hangs past this box, and a touch only reaches
          a child whose ancestors also contain the point — so the overhang plus the stepper's own
          44 dp slop has to be opened up at this level too (F-124). */}
      <View
        style={{ position: 'relative' }}
        hitSlop={{ bottom: STEPPER_OVERHANG + CARD_STEPPER_SLOP }}
      >
        <View
          className="bg-grouped rounded-card overflow-hidden"
          style={{ height: imageHeight }}
        >
          <ProductArtwork
            name={product.name}
            source={product.images[0]}
            style={{ flex: 1, opacity: soldOut ? tokens.opacity.disabled : 1 }}
          />
          {/* Sold-out wash (reference: red-subtle→transparent gradient + white veil,
              approximated flat) and the tilted stamp. The image keeps full alpha. */}
          {soldOut && (
            <>
              <View
                className="absolute inset-0"
                style={{ backgroundColor: SOLD_OUT_VEIL }}
              />
              <View className="absolute inset-0 items-center justify-center">
                <View
                  className="bg-surface items-center justify-center"
                  style={{
                    minWidth: 59,
                    maxWidth: 92,
                    height: 28,
                    paddingHorizontal: 10,
                    borderRadius: 6,
                    borderWidth: 1,
                    borderColor: tokens.color.soldOut,
                    transform: [{ rotate: '-8deg' }],
                  }}
                >
                  <Text className="font-figBold" style={{ fontSize: 11, color: tokens.color.soldOut }}>
                    SOLD OUT
                  </Text>
                </View>
              </View>
            </>
          )}
        </View>

        {/* FSSAI veg/non-veg mark (#27) — bottom-left per the reference cards. */}
        {product.isVeg !== undefined && (
          <View className="absolute" style={{ bottom: MARK_BOTTOM, left: 8 }}>
            <FoodTypeMark isVeg={product.isVeg} />
          </View>
        )}

        {/* Corner badges: BESTSELLER flush left, CHILLED inset at the top-right — but laid out as
            ONE wrapping row across the image's top edge, not as two independent absolutes on
            opposite corners. As two absolutes they collided: BESTSELLER is ~73 dp, CHILLED ~50 dp
            plus its 8 dp inset, and a Home-rail card's image is ~107 dp wide (`ProductRail` sizes
            cards at ~28% of the screen — the narrowest card the app renders). 73 + 58 > 107, so on
            the four products that satisfy both predicates in `productBadges.ts` the second one
            painted over the first and clipped the word mid-letter.

            One row makes Yoga do the avoidance instead of arithmetic: side by side wherever they
            fit (the wider PLP grid card, ~172 dp), CHILLED wrapped onto a second line where they do
            not, and both fully legible either way — including at a large font scale, where the row
            simply wraps sooner. Neither badge is suppressed and neither is truncated, so
            `productCardAccessibilityLabel` keeps announcing exactly what is drawn. `marginLeft:
            'auto'` reproduces the old right-alignment (auto margins resolve after line-breaking, so
            it never forces the wrap itself), and BESTSELLER keeps its flush 0,0 corner.

            Decorative overlay, so it declines touches rather than sitting across the card's whole
            top edge in the hit path. */}
        {(bestseller || chilled) && !soldOut && (
          <View
            className="absolute flex-row flex-wrap items-start"
            style={{ top: 0, left: 0, right: 0 }}
            pointerEvents="none"
          >
            {bestseller && <CornerBadge variant="bestseller" flushCorner />}
            {chilled && (
              <View
                style={{
                  marginLeft: 'auto',
                  marginTop: tokens.space.stateGap,
                  marginRight: tokens.space.stateGap,
                }}
              >
                <CornerBadge variant="chilled" />
              </View>
            )}
          </View>
        )}

        {/* Overlaps the image's bottom edge, right-aligned (center ~4 dp below edge).
            Sold-out items never show ADD. */}
        {variant && !soldOut && (
          <View
            className="absolute"
            hitSlop={CARD_STEPPER_SLOP}
            style={{ right: 6, bottom: -STEPPER_OVERHANG }}
          >
            <AddStepper product={product} variant={variant} size="card" />
          </View>
        )}
      </View>

      {/* Sold-out mutes the ENTIRE details column (name, rating, price). */}
      <View className="mt-5 px-0.5" style={{ opacity: soldOut ? 0.45 : 1 }}>
        {product.rating && (
          <View className="mb-1">
            <RatingRow value={product.rating.value} count={product.rating.count} compact />
          </View>
        )}
        <Text className="font-figMed text-ink text-sm" numberOfLines={2}>
          {product.name}
        </Text>

        {variant && (
          <View className="mt-2">
            <PriceBlock
              displayPrice={variant.displayPrice}
              displayOriginalPrice={variant.displayOriginalPrice}
              displayDiscount={variant.displayDiscount}
              unitLabel={variant.unitLabel}
            />
          </View>
        )}
      </View>
    </AnimatedPressable>
  );
}
