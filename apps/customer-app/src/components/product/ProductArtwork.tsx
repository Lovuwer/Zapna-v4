import { Image } from 'expo-image';
import { StyleSheet, View, type StyleProp, type ViewStyle } from 'react-native';

import { resolveServerMediaUri } from '../../api/media';
import { tokens, withAlpha } from '../../theme/tokens';

interface ProductArtworkProps {
  /** The product's own name. Names the node; never drawn and never announced (F-063). */
  name: string;
  /** Server-authored safe public reference for the approved primary image. */
  source?: string;
  /** Square edge in dp. Omit and pass `style` when the caller sizes by flex. */
  size?: number;
  /** Corner radius; omit when an ancestor already clips (e.g. `overflow: 'hidden'`). */
  borderRadius?: number;
  style?: StyleProp<ViewStyle>;
}

/**
 * The one place product artwork is decided.
 *
 * An approved server image wins. The generic packet mark is only the non-product fallback used
 * while an image is unavailable; the listing-read contract prevents that state from becoming a
 * customer-visible product during the pilot.
 *
 * Artwork is not an accessibility stop because every caller already names the product beside it.
 * Callers retain their existing dimensions and radius, so loading real art never moves a layout.
 */
export function ProductArtwork({ name, source, size, borderRadius, style }: ProductArtworkProps) {
  const uri = resolveServerMediaUri(source);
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
      {uri ? (
        <Image
          source={{ uri }}
          cachePolicy="memory-disk"
          contentFit="contain"
          placeholder={{ blurhash: tokens.media.remotePlaceholderBlurhash }}
          transition={tokens.motion.imageTransition}
          style={StyleSheet.absoluteFill}
        />
      ) : (
        <>
          <View style={styles.cap} />
          <View style={styles.body} />
        </>
      )}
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
  // Cap over body: one packet silhouette. Percentages keep the fallback legible at the 24 dp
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
