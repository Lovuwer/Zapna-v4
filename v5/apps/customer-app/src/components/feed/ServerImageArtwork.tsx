import { Image } from 'expo-image';
import { View, type StyleProp, type ViewStyle } from 'react-native';

import { resolveServerMediaUri } from '../../api/media';
import { tokens } from '../../theme/tokens';
import { ProductArtwork } from '../product/ProductArtwork';

interface ServerImageArtworkProps {
  source: string | null | undefined;
  name: string;
  style: StyleProp<ViewStyle>;
  borderRadius?: number;
  contentFit?: 'contain' | 'cover';
}

/**
 * Generic server-media atom shared by category cells and media rails.
 *
 * It resolves only the supplied media source. It never imports a content map or derives artwork
 * from a category, store, product, tab, or campaign identity.
 */
export function ServerImageArtwork({
  source,
  name,
  style,
  borderRadius = tokens.radius.card,
  contentFit = 'contain',
}: ServerImageArtworkProps) {
  const uri = resolveServerMediaUri(source);
  if (!uri) {
    return (
      <ProductArtwork
        name={name}
        borderRadius={borderRadius}
        style={style}
      />
    );
  }

  return (
    <View
      accessibilityElementsHidden
      importantForAccessibility="no-hide-descendants"
      style={[
        {
          backgroundColor: tokens.color.tileBg,
          borderRadius,
          overflow: 'hidden',
        },
        style,
      ]}
    >
      <Image
        source={{ uri }}
        cachePolicy="memory-disk"
        contentFit={contentFit}
        placeholder={{ blurhash: tokens.media.remotePlaceholderBlurhash }}
        transition={tokens.motion.imageTransition}
        style={{ flex: 1 }}
      />
    </View>
  );
}
