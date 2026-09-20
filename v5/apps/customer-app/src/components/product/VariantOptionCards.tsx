import { Pressable, Text, View } from 'react-native';
import type { Variant } from '../../api/types';
import { hapticSelect } from '../../lib/haptics';
import { tokens } from '../../theme/tokens';

const CARD_WIDTH = 100;
const CARD_MIN_HEIGHT = 93;

interface VariantOptionCardsProps {
  variants: Variant[];
  selectedId: string | null;
  onSelect: (variantId: string) => void;
}

/**
 * The 2-up grid of selectable variant cards used by ProductSheet's variant-select
 * and PDP layers (W4-2). Each card stacks label / % OFF / ₹price + strike / unit price;
 * the selected card carries a 2 px primary border, others a 1 px hairline border.
 */
export function VariantOptionCards({ variants, selectedId, onSelect }: VariantOptionCardsProps) {
  return (
    <View className="flex-row flex-wrap" style={{ gap: 12 }}>
      {variants.map((variant) => (
        <VariantOptionCard
          key={variant.id}
          variant={variant}
          selected={variant.id === selectedId}
          onPress={variant.inStock
            ? () => {
                hapticSelect();
                onSelect(variant.id);
              }
            : undefined}
        />
      ))}
    </View>
  );
}

function VariantOptionCard({
  variant,
  selected,
  onPress,
}: {
  variant: Variant;
  selected: boolean;
  onPress?: () => void;
}) {
  // Keep total footprint stable whether 1 px or 2 px border by compensating padding.
  const borderWidth = selected ? 2 : 1;
  return (
    <Pressable
      accessibilityRole="button"
      accessibilityState={{ selected, disabled: !variant.inStock }}
      accessibilityLabel={`Variant ${variant.label}`}
      disabled={!variant.inStock}
      onPress={onPress}
      style={{
        width: CARD_WIDTH,
        minHeight: CARD_MIN_HEIGHT,
        borderRadius: 14,
        borderWidth,
        borderColor: selected ? tokens.color.accentInk : tokens.color.border,
        padding: 12 - borderWidth,
        justifyContent: 'center',
        backgroundColor: tokens.color.surface,
        opacity: variant.inStock ? 1 : 0.52,
      }}
    >
      <Text className="font-figSemi text-ink" style={{ fontSize: 15 }} numberOfLines={1}>
        {variant.label}
      </Text>
      {/* F-106 — `NN% OFF` was rendered inline after the strike-through and ran past the card's
          own border. `plp.md` §"Select variant" specifies the stack as label / "% OFF" / price +
          strike / unit: the discount has always had its own line, and flattening it into the price
          row is what made a 76 dp content box hold ~98 dp of type. Restored, at the 12 sp the spec
          gives — the shrink to 11 sp was a symptom fix that never reclaimed enough width. The
          price row wraps so a four-figure price cannot re-open the same hole. */}
      {variant.displayDiscount && (
        <Text className="font-figSemi text-savings mt-0.5" style={{ fontSize: 12 }}>
          {variant.displayDiscount}
        </Text>
      )}
      {(variant.displayPrice || variant.displayOriginalPrice) && (
        <View className="flex-row flex-wrap items-baseline mt-0.5 gap-x-1">
          {variant.displayPrice && (
            <Text className="font-figBold text-ink" style={{ fontSize: 15 }}>
              {variant.displayPrice}
            </Text>
          )}
          {variant.displayOriginalPrice && (
            <Text className="font-fig text-strike line-through" style={{ fontSize: 12 }}>
              {variant.displayOriginalPrice}
            </Text>
          )}
        </View>
      )}
      <Text className="font-fig text-ink2 mt-0.5" style={{ fontSize: 11 }}>
        {variant.inStock ? variant.unitLabel : 'Sold out'}
      </Text>
    </Pressable>
  );
}
