import { Text, View } from 'react-native';
import { Ionicons } from '@expo/vector-icons';
import { formatRatingCount } from '../../lib/productBadges';
import { tokens } from '../../theme/tokens';

/**
 * The one rating treatment in the app (F-053).
 *
 * The same product used to render two ways: a **green** star with the count in **square brackets**
 * on every product card, and a **gold** star with the count in **parentheses** on the product
 * sheet. Two problems with the card's version, in order of weight:
 *
 * 1. Green is already load-bearing here — it is the FSSAI veg mark and the discount/savings
 *    colour (`tokens.color.positive` and `tokens.color.savings` are the same hex), so a green star
 *    read as a category signal rather than a rating. `tokens.color.star` is the recovered rating
 *    fill role (`rating_fill_color`), which is what the sheet was already using.
 * 2. Square brackets around a review count are not a storefront convention; parentheses are.
 *
 * The count also only passed through `formatRatingCount` on the card, so a 33,100-review product
 * read `[33.1k]` on its tile and `(33100)` on its sheet. One component, one call, both fixed.
 */
export function RatingRow({
  value,
  count,
  /** Product-card scale; the default is the larger product-sheet scale. */
  compact,
}: {
  value: number;
  count: number;
  compact?: boolean;
}) {
  return (
    <View className="flex-row items-center" style={{ gap: compact ? 3 : 4 }}>
      <Ionicons name="star" size={compact ? 11 : 13} color={tokens.color.star} />
      <Text className="font-figSemi text-ink" style={{ fontSize: compact ? 12 : 14 }}>
        {value.toFixed(1)}
      </Text>
      <Text className="font-fig text-ink2" style={{ fontSize: compact ? 11 : 12 }}>
        ({formatRatingCount(count)})
      </Text>
    </View>
  );
}
