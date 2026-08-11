import { StyleSheet, View, type StyleProp, type ViewStyle } from 'react-native';

import { tokens, withAlpha } from '../../theme/tokens';

interface ProductArtworkProps {
  /** The product's own name. Names the node; never drawn and never announced (F-063). */
  name: string;
  /** Square edge in dp. Omit and pass `style` when the caller sizes by flex. */
  size?: number;
  /** Corner radius; omit when an ancestor already clips (e.g. `overflow: 'hidden'`). */
  borderRadius?: number;
  style?: StyleProp<ViewStyle>;
}

/**
 * The ONE place product artwork is decided (F-007, owner-set).
 *
 * Zapna is a de-branded study reconstruction, so no product photography ships: a product renders
 * as a flat token-coloured tile carrying a generic packet mark. The mark is IDENTICAL for every
 * product — it must never be selected from the product id, which is what the one rule forbids
 * (docs/live-blueprint/00-FORMAT.md §6).
 *
 * F-063 — the tile is not an accessibility stop. Announcing the name here repeated the copy the
 * caller renders anyway, so every product read its own name twice, and the duplicate came from a
 * mark that carries no product information at all. The label stays as the node's declared name;
 * `importantForAccessibility` is what decides nobody hears it.
 *
 * The name is never drawn either: every caller already renders it beside or below the tile, and at
 * the 24–56 dp thumbnail sizes an in-tile copy clipped to two illegible lines.
 *
 * Callers pass their existing dimensions and radius, so swapping art never moves a layout.
 */
export function ProductArtwork({ name, size, borderRadius, style }: ProductArtworkProps) {
  return (
    <View
      accessibilityLabel={name}
      accessibilityElementsHidden
      importantForAccessibility="no"
      style={[
        styles.tile,
        size === undefined ? null : { width: size, height: size },
        borderRadius === undefined ? null : { borderRadius },
        style,
      ]}
    >
      <View style={styles.cap} />
      <View style={styles.body} />
    </View>
  );
}

const MARK = withAlpha(tokens.color.primary, 0.2);

const styles = StyleSheet.create({
  tile: {
    backgroundColor: tokens.color.tileBg,
    alignItems: 'center',
    justifyContent: 'center',
    overflow: 'hidden',
  },
  // Cap over body — one packet silhouette. Percentages so the same mark reads at the 24 dp
  // cart-pill thumb and the 150 dp product card without a per-caller variant.
  cap: {
    backgroundColor: MARK,
    width: '20%',
    height: '9%',
    borderTopLeftRadius: tokens.radius.thumbArt,
    borderTopRightRadius: tokens.radius.thumbArt,
  },
  body: {
    backgroundColor: MARK,
    width: '46%',
    height: '44%',
    borderRadius: tokens.radius.thumbArt,
  },
});
