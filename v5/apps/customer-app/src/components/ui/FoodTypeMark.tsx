import { View } from 'react-native';
import { tokens } from '../../theme/tokens';

interface FoodTypeMarkProps {
  isVeg: boolean;
  /** Outer square edge in px. Default 14 — the real DLS mark is a 16dp square. */
  size?: number;
}

/**
 * The standard India FSSAI food-type mark, drawn with plain `View`s (no SVG lib).
 * A rounded-corner square outline with a centered filled shape:
 *   veg     → green filled circle
 *   non-veg → red filled upward triangle (CSS-triangle via the border trick).
 * Proportions follow the FSSAI mark's standard geometry (16-unit viewport: ~25%
 * corner radius, inner shape ≈50% of the box). Colours live in tokens.ts.
 *
 * F-063: decorative. Its meaning belongs in the announcement of whatever card carries it —
 * `productCardAccessibilityLabel` ends every product sentence with Vegetarian/Non-vegetarian —
 * so a focusable mark would only be a second stop saying the same word. A future consumer that
 * does NOT name the food type in its own label must add it there, not un-hide this.
 */
export function FoodTypeMark({ isVeg, size = 14 }: FoodTypeMarkProps) {
  const color = isVeg ? tokens.color.savings : tokens.color.nonveg;
  const inner = Math.round(size * 0.5); // inner shape ≈ 50% of the box (real: 8/16)

  return (
    <View
      accessibilityElementsHidden
      importantForAccessibility="no"
      style={{
        width: size,
        height: size,
        borderRadius: Math.max(3, size * 0.28),
        borderWidth: 1.5,
        borderColor: color,
        alignItems: 'center',
        justifyContent: 'center',
        backgroundColor: tokens.color.surface,
      }}
    >
      {isVeg ? (
        <View style={{ width: inner, height: inner, borderRadius: inner / 2, backgroundColor: color }} />
      ) : (
        <View
          style={{
            width: 0,
            height: 0,
            borderLeftWidth: inner / 2,
            borderRightWidth: inner / 2,
            borderBottomWidth: inner * 0.85,
            borderLeftColor: 'transparent',
            borderRightColor: 'transparent',
            borderBottomColor: color,
          }}
        />
      )}
    </View>
  );
}
