import { Pressable, Text, View, useWindowDimensions } from 'react-native';
import { Image } from 'expo-image';
import { resolveTile } from '../../lib/images';
import { hapticTap } from '../../lib/haptics';
import { tokens } from '../../theme/tokens';
import { categoryGridLayout } from './categoryGridLayout';

export interface GridTile {
  id: string;
  name: string;
  image: string;
}

interface CategoryGridProps<T extends GridTile> {
  tiles: T[];
  onTilePress: (tile: T) => void;
  /** Tile background tint; defaults to the pale-amber tileBg token (W1-4). */
  tileBg?: string;
  /** Server-authored column count; existing callers retain the 4-column default. */
  columns?: number;
}

const COLUMNS = 4;

/**
 * 4-column grid of soft-tint image tiles with a 2-line caption below (W3-4).
 * Art is inset with padding and `contain`-fitted (not crop-filled); labels are
 * 13 sp / 500 ink. Used on Home (category sections) and the Categories tab.
 *
 * Tile width derives from the live window width per render (useWindowDimensions),
 * floored so 4 columns always fit — a module-level Dimensions constant went stale
 * when the window resized (web capture harness) and wrapped the 4th tile.
 */
export function CategoryGrid<T extends GridTile>({
  tiles,
  onTilePress,
  tileBg = tokens.color.tileBg,
  columns = COLUMNS,
}: CategoryGridProps<T>) {
  const { width } = useWindowDimensions();
  const { tileWidth, columnGap } = categoryGridLayout(width, columns);
  return (
    <View
      className="flex-row flex-wrap"
      style={{
        paddingHorizontal: tokens.space.feedEdge,
        // The floored tiles remain safe; the shared gap absorbs the fractional remainder.
        columnGap,
        rowGap: tokens.space.gridRowGap,
      }}
    >
      {tiles.map((tile) => (
        <Pressable
          key={tile.id}
          accessibilityRole="button"
          accessibilityLabel={tile.name}
          onPress={() => {
            hapticTap();
            onTilePress(tile);
          }}
          style={{ width: tileWidth }}
        >
          <View
            className="rounded-card overflow-hidden"
            style={{ width: tileWidth, height: tileWidth, backgroundColor: tileBg, padding: tokens.space.tileInset }}
          >
            <Image
              source={resolveTile(tile.image, tile.id)}
              contentFit="contain"
              transition={tokens.motion.imageTransition}
              style={{ flex: 1 }}
            />
          </View>
          <Text
            className="font-figMed text-ink text-center"
            style={{
              fontSize: tokens.type.body3.size,
              lineHeight: tokens.type.body3.lh,
              marginTop: tokens.space.tileLabelGap,
            }}
            numberOfLines={2}
          >
            {tile.name}
          </Text>
        </Pressable>
      ))}
    </View>
  );
}
