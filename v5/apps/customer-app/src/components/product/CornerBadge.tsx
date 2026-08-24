import { Text, View } from 'react-native';
import { Ionicons } from '@expo/vector-icons';
import { tokens } from '../../theme/tokens';
import type { CornerBadgeVariant } from '../../lib/productBadges';

/**
 * Image-corner badge (reference: BESTSELLER blue pill top-left, CHILLED ice tag
 * top-right). Server-driven in the reference app; variant-driven here — `CornerBadgeVariant` is
 * the whole set of labels that reach this component, so there are exactly two strings to fit.
 *
 * Both variants are rows that shrink and clip rather than spill: the box is sized by its label, so
 * the label must never be able to leave the box. `minHeight` rather than a fixed height for the
 * same reason vertically — at a large system font scale the text grows and the box has to grow
 * with it. Neither is a width for one particular word; the caller decides how much room a badge
 * gets (`ProductCard` lays them out in one wrapping row).
 */
export function CornerBadge({
  variant,
  flushCorner,
}: {
  variant: CornerBadgeVariant;
  /** Squares the left radii so the badge hugs the image's top-left corner. */
  flushCorner?: boolean;
}) {
  if (variant === 'chilled') {
    return (
      <View
        className="flex-row items-center"
        style={{
          minHeight: 18,
          paddingHorizontal: 6,
          borderRadius: 6,
          backgroundColor: tokens.color.tileBg,
          gap: 3,
          flexShrink: 1,
        }}
      >
        <Ionicons name="snow" size={9} color={tokens.color.accentInk} />
        <Text
          className="font-figBold text-accentInk"
          numberOfLines={1}
          style={{ fontSize: 9, letterSpacing: 0.4, flexShrink: 1 }}
        >
          CHILLED
        </Text>
      </View>
    );
  }
  return (
    <View
      className="bg-primary items-center justify-center"
      style={{
        height: 18,
        paddingHorizontal: 6,
        borderRadius: 6,
        ...(flushCorner ? { borderTopLeftRadius: 0, borderBottomLeftRadius: 0, borderTopRightRadius: 0 } : null),
      }}
    >
      <Text className="font-figBold text-onPrimary" style={{ fontSize: 10, letterSpacing: 0.4 }}>
        BESTSELLER
      </Text>
    </View>
  );
}
